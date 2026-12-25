package connectorauthorization

import (
	"errors"
	"strings"
	"time"
)

const (
	connectorAuthorizationVerdictMemoryLimit = time.Minute
	inactiveAuthorizationVerdictMemoryLimit  = 15 * time.Second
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
	protectedResourceUrl string,
) bool {
	return connectorAuthorizationDomain.isActive &&
		connectorAuthorizationDomain.audience == strings.TrimSuffix(protectedResourceUrl, "/")
}

func (connectorAuthorizationDomain ConnectorAuthorizationDomain) RememberedUntil(now time.Time) time.Time {
	if !connectorAuthorizationDomain.isActive {
		return now.Add(inactiveAuthorizationVerdictMemoryLimit)
	}

	memoryLimit := now.Add(connectorAuthorizationVerdictMemoryLimit)
	if !connectorAuthorizationDomain.expiresAt.IsZero() &&
		connectorAuthorizationDomain.expiresAt.Before(memoryLimit) {
		return connectorAuthorizationDomain.expiresAt
	}

	return memoryLimit
}

func (connectorAuthorizationDomain ConnectorAuthorizationDomain) ToDto() ConnectorAuthorizationDto {
	return ConnectorAuthorizationDto{
		Subject:   connectorAuthorizationDomain.subject,
		ExpiresAt: connectorAuthorizationDomain.expiresAt,
	}
}
