package connectorauthorization

import (
	"errors"
	"strings"
	"time"
)

// How long a verdict is remembered: at most this long for an active one, and shorter for an inactive one.
const (
	activeVerdictLifetime   = time.Minute
	inactiveVerdictLifetime = 15 * time.Second
)

var ErrConnectorAuthorizationRejected = errors.New("外掛授權無效，或不是發給這個外掛的")

type ConnectorAuthorizationDomain struct {
	isActive  bool
	subject   string
	audience  string
	expiresAt time.Time
}

func NewConnectorAuthorizationDomain(
	inspection ConnectorAuthorizationInspectionVo,
) ConnectorAuthorizationDomain {
	return ConnectorAuthorizationDomain{
		isActive:  inspection.IsActive,
		subject:   inspection.Subject,
		audience:  strings.TrimSuffix(strings.TrimSpace(inspection.Audience), "/"),
		expiresAt: inspection.ExpiresAt,
	}
}

func (connectorAuthorizationDomain ConnectorAuthorizationDomain) IsActive() bool {
	return connectorAuthorizationDomain.isActive
}

func (connectorAuthorizationDomain ConnectorAuthorizationDomain) IsGrantedTo(
	protectedResourceURL string,
) bool {
	return connectorAuthorizationDomain.isActive &&
		connectorAuthorizationDomain.audience == strings.TrimSuffix(protectedResourceURL, "/")
}

func (connectorAuthorizationDomain ConnectorAuthorizationDomain) RememberedUntil(now time.Time) time.Time {
	if !connectorAuthorizationDomain.isActive {
		return now.Add(inactiveVerdictLifetime)
	}

	lifetimeEnd := now.Add(activeVerdictLifetime)
	if !connectorAuthorizationDomain.expiresAt.IsZero() &&
		connectorAuthorizationDomain.expiresAt.Before(lifetimeEnd) {
		return connectorAuthorizationDomain.expiresAt
	}

	return lifetimeEnd
}

func (connectorAuthorizationDomain ConnectorAuthorizationDomain) ToDto() ConnectorAuthorizationDto {
	return ConnectorAuthorizationDto{
		Subject:   connectorAuthorizationDomain.subject,
		ExpiresAt: connectorAuthorizationDomain.expiresAt,
	}
}
