package connectorauthorization

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"

	"github.com/modelcontextprotocol/go-sdk/auth"
	"github.com/modelcontextprotocol/go-sdk/oauthex"

	"github.com/CodeMachine0121/go-trading-mcp/internal/domainerror"
)

// Handler guards the way in and says where an authorization can be obtained.
type Handler struct {
	useCase                *ConnectorAuthorizationUseCase
	protectedResourceURL   string
	resourceMetadataURL    string
	authorizationServerURL string
}

// NewHandler takes the addresses that the metadata and a rejection point to.
func NewHandler(
	useCase *ConnectorAuthorizationUseCase,
	protectedResourceURL string,
	resourceMetadataURL string,
	authorizationServerURL string,
) *Handler {
	return &Handler{
		useCase:                useCase,
		protectedResourceURL:   protectedResourceURL,
		resourceMetadataURL:    resourceMetadataURL,
		authorizationServerURL: authorizationServerURL,
	}
}

// Deps is what the composition root hands over.
type Deps struct {
	Handler *Handler
	// MetadataPaths are the addresses at which the metadata can be read, all with the same answer.
	MetadataPaths []string
}

// Register serves the metadata that tells a client where to obtain an authorization.
func Register(mux *http.ServeMux, deps Deps) {
	metadataHandler := auth.ProtectedResourceMetadataHandler(&oauthex.ProtectedResourceMetadata{
		Resource:               deps.Handler.protectedResourceURL,
		AuthorizationServers:   []string{deps.Handler.authorizationServerURL},
		BearerMethodsSupported: []string{"header"},
	})
	for _, path := range deps.MetadataPaths {
		mux.Handle(path, metadataHandler)
	}
}

// Guard lets a request through to the handler only with an authorization that was granted to this connector.
func (h *Handler) Guard(next http.Handler) http.Handler {
	verify := func(ctx context.Context, accessToken string, _ *http.Request) (*auth.TokenInfo, error) {
		authorizationDto, err := h.useCase.VerifyConnectorAuthorization(ctx, accessToken)
		// Unreachable must not read as a rejection, or the person is sent to sign in again.
		switch {
		case err == nil:
			return &auth.TokenInfo{UserID: authorizationDto.Subject, Expiration: authorizationDto.ExpiresAt}, nil
		case errors.Is(err, ErrConnectorAuthorizationRejected):
			return nil, fmt.Errorf("%w：%s", auth.ErrInvalidToken, err.Error())
		case errors.Is(err, domainerror.ErrTradingServiceTimedOut):
			slog.Error("確認外掛授權逾時", slog.String("error", err.Error()))
			return nil, domainerror.ErrTradingServiceTimedOut
		default:
			slog.Error("確認外掛授權失敗", slog.String("error", err.Error()))
			return nil, domainerror.ErrTradingServiceUnreachable
		}
	}

	return auth.RequireBearerToken(verify, &auth.RequireBearerTokenOptions{
		ResourceMetadataURL: h.resourceMetadataURL,
	})(next)
}
