package tradingservice

import (
	"time"

	"github.com/CodeMachine0121/go-trading-mcp/internal/connectorauthorization"
)

type connectorAuthorizationInspectionWire struct {
	IsActive   bool   `json:"active"`
	Subject    string `json:"sub"`
	Audience   string `json:"aud"`
	Expiration int64  `json:"exp"`
}

func (connectorAuthorizationInspectionWire connectorAuthorizationInspectionWire) ToConnectorAuthorizationInspectionVo() connectorauthorization.ConnectorAuthorizationInspectionVo {
	expiresAt := time.Time{}
	if connectorAuthorizationInspectionWire.Expiration > 0 {
		expiresAt = time.Unix(connectorAuthorizationInspectionWire.Expiration, 0)
	}

	return connectorauthorization.ConnectorAuthorizationInspectionVo{
		IsActive:  connectorAuthorizationInspectionWire.IsActive,
		Subject:   connectorAuthorizationInspectionWire.Subject,
		Audience:  connectorAuthorizationInspectionWire.Audience,
		ExpiresAt: expiresAt,
	}
}
