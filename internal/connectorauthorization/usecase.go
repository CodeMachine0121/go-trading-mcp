package connectorauthorization

import (
	"context"
	"time"
)

// ConnectorAuthorizationUseCase says whether an authorization was granted to this connector.
type ConnectorAuthorizationUseCase struct {
	verdictInspections   *verdictInspections
	protectedResourceURL string
}

// NewConnectorAuthorizationUseCase takes the address an authorization has to be granted to.
func NewConnectorAuthorizationUseCase(
	connectorAuthorizationProxy IConnectorAuthorizationProxy,
	connectorAuthorizationVerdictRepository IConnectorAuthorizationVerdictRepository,
	now func() time.Time,
	protectedResourceURL string,
) *ConnectorAuthorizationUseCase {
	return &ConnectorAuthorizationUseCase{
		verdictInspections: &verdictInspections{
			connectorAuthorizationProxy:             connectorAuthorizationProxy,
			connectorAuthorizationVerdictRepository: connectorAuthorizationVerdictRepository,
			now:                                     now,
		},
		protectedResourceURL: protectedResourceURL,
	}
}

// VerifyConnectorAuthorization returns whose authorization it is, ErrConnectorAuthorizationRejected for one that does
// not count here, or another error when no verdict was obtained.
func (c *ConnectorAuthorizationUseCase) VerifyConnectorAuthorization(
	ctx context.Context,
	accessToken string,
) (ConnectorAuthorizationDto, error) {
	verdict, err := c.verdictInspections.VerdictOn(ctx, accessToken)
	if err != nil {
		return ConnectorAuthorizationDto{}, err
	}

	if !verdict.IsGrantedTo(c.protectedResourceURL) {
		return ConnectorAuthorizationDto{}, ErrConnectorAuthorizationRejected
	}

	return verdict.ToDto(), nil
}
