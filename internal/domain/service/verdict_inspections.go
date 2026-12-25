package service

import (
	"context"
	"crypto/sha256"
	"encoding/hex"

	"golang.org/x/sync/singleflight"

	_interface "github.com/CodeMachine0121/go-trading-mcp/internal/domain/interface"
	"github.com/CodeMachine0121/go-trading-mcp/internal/domain/models/domains"
)

// verdictInspections asks the trading service for the verdict on an authorization, once for everybody who waits for the
// same one, and remembers the answer.
type verdictInspections struct {
	tradingServiceProxy                     _interface.ITradingServiceProxy
	connectorAuthorizationVerdictRepository _interface.IConnectorAuthorizationVerdictRepository
	clock                                   _interface.IClock
	running                                 singleflight.Group
}

// VerdictOn returns the remembered verdict, or waits for a fresh one. A caller whose context ends stops waiting; the
// question goes on for the others. No verdict is an error, and is not remembered.
func (i *verdictInspections) VerdictOn(
	ctx context.Context,
	accessToken string,
) (domains.ConnectorAuthorizationDomain, error) {
	if verdict, isRemembered := i.connectorAuthorizationVerdictRepository.Find(accessToken, i.clock.Now()); isRemembered {
		return verdict, nil
	}

	fingerprint := sha256.Sum256([]byte(accessToken))
	results := i.running.DoChan(hex.EncodeToString(fingerprint[:]), func() (any, error) {
		// A question that ended just before this one began has already been answered.
		if verdict, isRemembered := i.connectorAuthorizationVerdictRepository.Find(accessToken, i.clock.Now()); isRemembered {
			return verdict, nil
		}

		// Detach caller cancellation so one caller giving up does not fail sibling
		// callers coalesced onto the same introspection call; the proxy's own
		// request timeout still bounds the upstream RPC.
		inspection, err := i.tradingServiceProxy.InspectConnectorAuthorization(context.WithoutCancel(ctx), accessToken)
		if err != nil {
			return domains.ConnectorAuthorizationDomain{}, err
		}

		verdict := domains.NewConnectorAuthorizationDomain(inspection)
		i.connectorAuthorizationVerdictRepository.Save(accessToken, verdict, i.clock.Now())

		return verdict, nil
	})

	select {
	case <-ctx.Done():
		return domains.ConnectorAuthorizationDomain{}, ctx.Err()
	case result := <-results:
		if result.Err != nil {
			return domains.ConnectorAuthorizationDomain{}, result.Err
		}

		return result.Val.(domains.ConnectorAuthorizationDomain), nil
	}
}
