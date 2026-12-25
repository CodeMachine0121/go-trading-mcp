package connectorauthorization

import (
	"context"
)

type ConnectorAuthorizationApplication struct {
	connectorAuthorizationService *ConnectorAuthorizationService
}

func NewConnectorAuthorizationApplication(
	connectorAuthorizationService *ConnectorAuthorizationService,
) *ConnectorAuthorizationApplication {
	return &ConnectorAuthorizationApplication{connectorAuthorizationService: connectorAuthorizationService}
}

func (connectorAuthorizationApplication *ConnectorAuthorizationApplication) VerifyConnectorAuthorization(
	ctx context.Context,
	accessToken string,
) (ConnectorAuthorizationDto, error) {
	return connectorAuthorizationApplication.connectorAuthorizationService.
		VerifyConnectorAuthorization(ctx, accessToken)
}
