package connectorauthorization

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"time"

	"golang.org/x/sync/singleflight"
)

// verdictInspections gets the verdict on an authorization from the trading service, once for everybody who waits for
// the same one, and remembers it.
type verdictInspections struct {
	connectorAuthorizationProxy             IConnectorAuthorizationProxy
	connectorAuthorizationVerdictRepository IConnectorAuthorizationVerdictRepository
	now                                     func() time.Time
	running                                 singleflight.Group
}

// VerdictOn returns the remembered verdict, or waits for a fresh one. A caller whose context ends stops waiting; the
// inspection goes on for the others. No verdict is an error, and is not remembered.
func (i *verdictInspections) VerdictOn(
	ctx context.Context,
	accessToken string,
) (ConnectorAuthorizationDomain, error) {
	if verdict, isRemembered := i.connectorAuthorizationVerdictRepository.Find(accessToken, i.now()); isRemembered {
		return verdict, nil
	}

	fingerprint := sha256.Sum256([]byte(accessToken))
	results := i.running.DoChan(hex.EncodeToString(fingerprint[:]), func() (any, error) {
		// An inspection that ended just before this one began has already brought the verdict.
		if verdict, isRemembered := i.connectorAuthorizationVerdictRepository.Find(accessToken, i.now()); isRemembered {
			return verdict, nil
		}

		// One caller that gives up must not end the inspection the others wait for. The proxy's own wait limit still
		// ends it.
		inspection, err := i.connectorAuthorizationProxy.Inspect(context.WithoutCancel(ctx), accessToken)
		if err != nil {
			return ConnectorAuthorizationDomain{}, err
		}

		verdict := NewConnectorAuthorizationDomain(inspection)
		i.connectorAuthorizationVerdictRepository.Save(accessToken, verdict, i.now())

		return verdict, nil
	})

	select {
	case <-ctx.Done():
		return ConnectorAuthorizationDomain{}, ctx.Err()
	case result := <-results:
		if result.Err != nil {
			return ConnectorAuthorizationDomain{}, result.Err
		}

		return result.Val.(ConnectorAuthorizationDomain), nil
	}
}
