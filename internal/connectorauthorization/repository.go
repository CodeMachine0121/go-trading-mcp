package connectorauthorization

import (
	"context"
	"time"
)

//go:generate go tool mockgen -source=repository.go -destination=repository_mock.go -package=connectorauthorization -mock_names=IConnectorAuthorizationProxy=MockConnectorAuthorizationProxy,IConnectorAuthorizationVerdictRepository=MockConnectorAuthorizationVerdictRepository,IClock=MockClock

// IConnectorAuthorizationProxy asks whoever grants the authorizations about one of them.
type IConnectorAuthorizationProxy interface {
	// Inspect returns the judgement. The error means none was obtained; a rejection comes back as inactive.
	Inspect(ctx context.Context, accessToken string) (ConnectorAuthorizationInspectionVo, error)
}

type IConnectorAuthorizationVerdictRepository interface {
	Find(accessToken string, now time.Time) (ConnectorAuthorizationDomain, bool)
	Save(accessToken string, verdict ConnectorAuthorizationDomain, now time.Time)
}

type IClock interface {
	Now() time.Time
}
