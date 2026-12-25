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
		authorizationDto, verificationError := h.useCase.VerifyConnectorAuthorization(ctx, accessToken)
		// Unreachable must not read as a rejection, or the person is sent to sign in again.
		switch {
		case verificationError == nil:
			return &auth.TokenInfo{UserID: authorizationDto.Subject, Expiration: authorizationDto.ExpiresAt}, nil
		case errors.Is(verificationError, ErrConnectorAuthorizationRejected):
			return nil, fmt.Errorf("%w：%s", auth.ErrInvalidToken, verificationError.Error())
		case errors.Is(verificationError, domainerror.ErrTradingServiceTimedOut):
			slog.Error("確認外掛授權逾時", slog.String("error", verificationError.Error()))
			return nil, domainerror.ErrTradingServiceTimedOut
		default:
			slog.Error("確認外掛授權失敗", slog.String("error", verificationError.Error()))
			return nil, domainerror.ErrTradingServiceUnreachable
		}
	}

	return auth.RequireBearerToken(verify, &auth.RequireBearerTokenOptions{
		ResourceMetadataURL: h.resourceMetadataURL,
	})(next)
}
