package service

import (
	"context"
	"crypto/sha256"
	"encoding/hex"

	"golang.org/x/sync/singleflight"

	_interface "github.com/CodeMachine0121/go-trading-mcp/internal/domain/interface"
	"github.com/CodeMachine0121/go-trading-mcp/internal/domain/models/domains"
	"github.com/CodeMachine0121/go-trading-mcp/internal/domain/models/dto"
)

type ConnectorAuthorizationService struct {
	tradingServiceProxy                     _interface.ITradingServiceProxy
	connectorAuthorizationVerdictRepository _interface.IConnectorAuthorizationVerdictRepository
	clock                                   _interface.IClock
	protectedResourceUrl                    string
	inspections                             singleflight.Group
}

func NewConnectorAuthorizationService(
	tradingServiceProxy _interface.ITradingServiceProxy,
	connectorAuthorizationVerdictRepository _interface.IConnectorAuthorizationVerdictRepository,
	clock _interface.IClock,
	protectedResourceUrl string,
) *ConnectorAuthorizationService {
	return &ConnectorAuthorizationService{
		tradingServiceProxy:                     tradingServiceProxy,
		connectorAuthorizationVerdictRepository: connectorAuthorizationVerdictRepository,
		clock:                                   clock,
		protectedResourceUrl:                    protectedResourceUrl,
	}
}

func (connectorAuthorizationService *ConnectorAuthorizationService) VerifyConnectorAuthorization(
	ctx context.Context,
	accessToken string,
) (dto.ConnectorAuthorizationDto, error) {
	now := connectorAuthorizationService.clock.Now()

	verdict, isRemembered := connectorAuthorizationService.connectorAuthorizationVerdictRepository.Find(accessToken, now)
	if !isRemembered {
		fingerprint := sha256.Sum256([]byte(accessToken))
		resultChannel := connectorAuthorizationService.inspections.DoChan(
			hex.EncodeToString(fingerprint[:]),
			func() (any, error) {
				checkNow := connectorAuthorizationService.clock.Now()
				if cachedVerdict, isCached := connectorAuthorizationService.
					connectorAuthorizationVerdictRepository.Find(accessToken, checkNow); isCached {
					return cachedVerdict, nil
				}

				// Detach caller cancellation so one caller giving up does not fail sibling
				// callers coalesced onto the same introspection call; the proxy's own
				// request timeout still bounds the upstream RPC.
				inspection, inspectionError := connectorAuthorizationService.tradingServiceProxy.
					InspectConnectorAuthorization(context.WithoutCancel(ctx), accessToken)
				if inspectionError != nil {
					return domains.ConnectorAuthorizationDomain{}, inspectionError
				}

				freshVerdict := domains.NewConnectorAuthorizationDomain(inspection)
				connectorAuthorizationService.connectorAuthorizationVerdictRepository.
					Save(accessToken, freshVerdict, connectorAuthorizationService.clock.Now())

				return freshVerdict, nil
			},
		)

		select {
		case <-ctx.Done():
			return dto.ConnectorAuthorizationDto{}, ctx.Err()
		case result := <-resultChannel:
			if result.Err != nil {
				return dto.ConnectorAuthorizationDto{}, result.Err
			}

			verdict = result.Val.(domains.ConnectorAuthorizationDomain)
		}
	}

	if !verdict.IsGrantedTo(connectorAuthorizationService.protectedResourceUrl) {
		return dto.ConnectorAuthorizationDto{}, domains.ErrConnectorAuthorizationRejected
	}

	return verdict.ToDto(), nil
}
