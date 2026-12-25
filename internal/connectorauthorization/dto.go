package connectorauthorization

import "time"

// ConnectorAuthorizationDto is an authorization that was granted to this connector.
type ConnectorAuthorizationDto struct {
	Subject   string
	ExpiresAt time.Time
}
