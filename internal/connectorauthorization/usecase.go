package connectorauthorization

import (
	"context"
)

type ConnectorAuthorizationService struct {
	verdictInspections   *verdictInspections
	protectedResourceUrl string
}

func NewConnectorAuthorizationService(
	tradingServiceProxy IConnectorAuthorizationProxy,
	connectorAuthorizationVerdictRepository IConnectorAuthorizationVerdictRepository,
	clock IClock,
	protectedResourceUrl string,
) *ConnectorAuthorizationService {
	return &ConnectorAuthorizationService{
		verdictInspections: &verdictInspections{
			tradingServiceProxy:                     tradingServiceProxy,
			connectorAuthorizationVerdictRepository: connectorAuthorizationVerdictRepository,
			clock:                                   clock,
		},
		protectedResourceUrl: protectedResourceUrl,
	}
}

func (connectorAuthorizationService *ConnectorAuthorizationService) VerifyConnectorAuthorization(
	ctx context.Context,
	accessToken string,
) (ConnectorAuthorizationDto, error) {
	verdict, inspectionError := connectorAuthorizationService.verdictInspections.VerdictOn(ctx, accessToken)
	if inspectionError != nil {
		return ConnectorAuthorizationDto{}, inspectionError
	}

	if !verdict.IsGrantedTo(connectorAuthorizationService.protectedResourceUrl) {
		return ConnectorAuthorizationDto{}, ErrConnectorAuthorizationRejected
	}

	return verdict.ToDto(), nil
}
