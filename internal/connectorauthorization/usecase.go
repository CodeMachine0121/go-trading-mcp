package connectorauthorization

import (
	"context"
	"time"
)

// ConnectorAuthorizationUseCase says whether an authorization was granted to this connector.
type ConnectorAuthorizationUseCase struct {
	verdictInspections   *verdictInspections
	protectedResourceUrl string
}

func NewConnectorAuthorizationUseCase(
	connectorAuthorizationProxy IConnectorAuthorizationProxy,
	connectorAuthorizationVerdictRepository IConnectorAuthorizationVerdictRepository,
	now func() time.Time,
	protectedResourceUrl string,
) *ConnectorAuthorizationUseCase {
	return &ConnectorAuthorizationUseCase{
		verdictInspections: &verdictInspections{
			connectorAuthorizationProxy:             connectorAuthorizationProxy,
			connectorAuthorizationVerdictRepository: connectorAuthorizationVerdictRepository,
			now:                                     now,
		},
		protectedResourceUrl: protectedResourceUrl,
	}
}

// VerifyConnectorAuthorization returns whose authorization it is, ErrConnectorAuthorizationRejected for one that does not
// count here, or another error when no judgement was obtained.
func (connectorAuthorizationUseCase *ConnectorAuthorizationUseCase) VerifyConnectorAuthorization(
	ctx context.Context,
	accessToken string,
) (ConnectorAuthorizationDto, error) {
	verdict, inspectionError := connectorAuthorizationUseCase.verdictInspections.VerdictOn(ctx, accessToken)
	if inspectionError != nil {
		return ConnectorAuthorizationDto{}, inspectionError
	}

	if !verdict.IsGrantedTo(connectorAuthorizationUseCase.protectedResourceUrl) {
		return ConnectorAuthorizationDto{}, ErrConnectorAuthorizationRejected
	}

	return verdict.ToDto(), nil
}
