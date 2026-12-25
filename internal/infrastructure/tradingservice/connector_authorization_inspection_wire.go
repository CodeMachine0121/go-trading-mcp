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

// ToConnectorAuthorizationInspectionVo is the inspection without its wire format.
func (c connectorAuthorizationInspectionWire) ToConnectorAuthorizationInspectionVo() connectorauthorization.ConnectorAuthorizationInspectionVo {
	expiresAt := time.Time{}
	if c.Expiration > 0 {
		expiresAt = time.Unix(c.Expiration, 0)
	}

	return connectorauthorization.ConnectorAuthorizationInspectionVo{
		IsActive:  c.IsActive,
		Subject:   c.Subject,
		Audience:  c.Audience,
		ExpiresAt: expiresAt,
	}
}
