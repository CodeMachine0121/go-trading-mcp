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

// ErrConnectorAuthorizationRejected means the trading service gave a verdict and it was no: the authorization is not
// active, or was granted to something else.
var ErrConnectorAuthorizationRejected = errors.New("外掛授權無效，或不是發給這個外掛的")

// ConnectorAuthorizationDomain is the verdict on one authorization.
type ConnectorAuthorizationDomain struct {
	isActive  bool
	subject   string
	audience  string
	expiresAt time.Time
}

// NewConnectorAuthorizationDomain drops the slash an audience may end with, because it names the same address without
// it.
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

// IsActive says nothing about whom the authorization was granted to; IsGrantedTo does.
func (c ConnectorAuthorizationDomain) IsActive() bool {
	return c.isActive
}

// IsGrantedTo is whether the authorization is active and was granted to this address.
func (c ConnectorAuthorizationDomain) IsGrantedTo(
	protectedResourceURL string,
) bool {
	return c.isActive &&
		c.audience == strings.TrimSuffix(protectedResourceURL, "/")
}

// RememberedUntil is never later than the moment the authorization itself expires.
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

// ToDto is whose authorization it is and when it expires. It does not say whether it counts here.
func (c ConnectorAuthorizationDomain) ToDto() ConnectorAuthorizationDto {
	return ConnectorAuthorizationDto{
		Subject:   c.subject,
		ExpiresAt: c.expiresAt,
	}
}
