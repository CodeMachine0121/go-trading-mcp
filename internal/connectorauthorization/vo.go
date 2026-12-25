package connectorauthorization

import "time"

// ConnectorAuthorizationInspectionVo is what the trading service says about one authorization. ExpiresAt is zero when
// it does not say when the authorization expires.
type ConnectorAuthorizationInspectionVo struct {
	IsActive  bool
	Subject   string
	Audience  string
	ExpiresAt time.Time
}
