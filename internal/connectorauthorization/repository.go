package connectorauthorization

import (
	"context"
	"time"
)

//go:generate go tool mockgen -source=repository.go -destination=repository_mock.go -package=connectorauthorization -mock_names=IConnectorAuthorizationProxy=MockConnectorAuthorizationProxy,IConnectorAuthorizationVerdictRepository=MockConnectorAuthorizationVerdictRepository

// IConnectorAuthorizationProxy gets the verdict on an authorization from whoever grants them.
type IConnectorAuthorizationProxy interface {
	// Inspect returns the verdict. The error means none was obtained; a rejection comes back as inactive.
	Inspect(ctx context.Context, accessToken string) (ConnectorAuthorizationInspectionVo, error)
}

// IConnectorAuthorizationVerdictRepository remembers verdicts for a short time.
type IConnectorAuthorizationVerdictRepository interface {
	// Find returns false when no verdict is remembered, or not any more at this time.
	Find(accessToken string, now time.Time) (ConnectorAuthorizationDomain, bool)
	// Save takes the place of an earlier verdict on the same authorization.
	Save(accessToken string, verdict ConnectorAuthorizationDomain, now time.Time)
}
