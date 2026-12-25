package connectorauthorization

import (
	"context"
	"time"
)

//go:generate go tool mockgen -source=repository.go -destination=repository_mock.go -package=connectorauthorization -mock_names=IConnectorAuthorizationProxy=MockConnectorAuthorizationProxy,IConnectorAuthorizationVerdictRepository=MockConnectorAuthorizationVerdictRepository,IClock=MockClock

type IConnectorAuthorizationProxy interface {
	// The error means no judgement was obtained; a rejection comes back as inactive.
	InspectConnectorAuthorization(
		ctx context.Context,
		accessToken string,
	) (ConnectorAuthorizationInspectionVo, error)
}

type IConnectorAuthorizationVerdictRepository interface {
	Find(accessToken string, now time.Time) (ConnectorAuthorizationDomain, bool)
	Save(accessToken string, verdict ConnectorAuthorizationDomain, now time.Time)
}

type IClock interface {
	Now() time.Time
}
