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

func (c ConnectorAuthorizationDomain) IsActive() bool {
	return c.isActive
}

func (c ConnectorAuthorizationDomain) IsGrantedTo(
	protectedResourceURL string,
) bool {
	return c.isActive &&
		c.audience == strings.TrimSuffix(protectedResourceURL, "/")
}

func (c ConnectorAuthorizationDomain) RememberedUntil(now time.Time) time.Time {
	if !c.isActive {
		return now.Add(inactiveVerdictLifetime)
	}

	lifetimeEnd := now.Add(activeVerdictLifetime)
	if !c.expiresAt.IsZero() &&
		c.expiresAt.Before(lifetimeEnd) {
		return c.expiresAt
	}

	return lifetimeEnd
}

func (c ConnectorAuthorizationDomain) ToDto() ConnectorAuthorizationDto {
	return ConnectorAuthorizationDto{
		Subject:   c.subject,
		ExpiresAt: c.expiresAt,
	}
}
