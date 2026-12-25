package controller

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"

	"github.com/modelcontextprotocol/go-sdk/auth"
	"github.com/modelcontextprotocol/go-sdk/oauthex"

	"github.com/CodeMachine0121/go-trading-mcp/internal/application"
	"github.com/CodeMachine0121/go-trading-mcp/internal/domain/models/domains"
	"github.com/CodeMachine0121/go-trading-mcp/internal/domainerror"
)

type ConnectorAuthorizationController struct {
	connectorAuthorizationApplication *application.ConnectorAuthorizationApplication
	protectedResourceUrl              string
	resourceMetadataUrl               string
	authorizationServerUrl            string
}

func NewConnectorAuthorizationController(
	connectorAuthorizationApplication *application.ConnectorAuthorizationApplication,
	protectedResourceUrl string,
	resourceMetadataUrl string,
	authorizationServerUrl string,
) *ConnectorAuthorizationController {
	return &ConnectorAuthorizationController{
		connectorAuthorizationApplication: connectorAuthorizationApplication,
		protectedResourceUrl:              protectedResourceUrl,
		resourceMetadataUrl:               resourceMetadataUrl,
		authorizationServerUrl:            authorizationServerUrl,
	}
}

// Guard lets a request through to the handler only with an authorization that was granted to this connector.
func (connectorAuthorizationController *ConnectorAuthorizationController) Guard(handler http.Handler) http.Handler {
	verify := func(ctx context.Context, accessToken string, _ *http.Request) (*auth.TokenInfo, error) {
		authorizationDto, verificationError := connectorAuthorizationController.connectorAuthorizationApplication.
			VerifyConnectorAuthorization(ctx, accessToken)
		// Unreachable must not read as a rejection, or the person is sent to sign in again.
		switch {
		case verificationError == nil:
			return &auth.TokenInfo{UserID: authorizationDto.Subject, Expiration: authorizationDto.ExpiresAt}, nil
		case errors.Is(verificationError, domains.ErrConnectorAuthorizationRejected):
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
		ResourceMetadataURL: connectorAuthorizationController.resourceMetadataUrl,
	})(handler)
}

func (connectorAuthorizationController *ConnectorAuthorizationController) MetadataHandler() http.Handler {
	return auth.ProtectedResourceMetadataHandler(&oauthex.ProtectedResourceMetadata{
		Resource:               connectorAuthorizationController.protectedResourceUrl,
		AuthorizationServers:   []string{connectorAuthorizationController.authorizationServerUrl},
		BearerMethodsSupported: []string{"header"},
	})
}
