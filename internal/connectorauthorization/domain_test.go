package connectorauthorization

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

const thisConnector = "https://trading-mcp.example.com/mcp"

var judgedAt = time.Date(2026, 9, 27, 12, 0, 0, 0, time.UTC)

func TestConnectorAuthorizationDomain_AConnectorAuthorizationCountsOnlyWhenLiveAndIssuedForThisConnector(t *testing.T) {
	testCases := []struct {
		name          string
		inspection    ConnectorAuthorizationInspectionVo
		expectedGrant bool
	}{
		{"active and granted to this connector", ConnectorAuthorizationInspectionVo{IsActive: true, Audience: thisConnector}, true},
		{"granted to this address with a trailing slash", ConnectorAuthorizationInspectionVo{IsActive: true, Audience: thisConnector + "/"}, true},
		{"granted to another service", ConnectorAuthorizationInspectionVo{IsActive: true, Audience: "https://elsewhere.example.com/mcp"}, false},
		{"granted to nobody, as a website sign-in is", ConnectorAuthorizationInspectionVo{IsActive: true, Audience: ""}, false},
		{"no longer active", ConnectorAuthorizationInspectionVo{IsActive: false, Audience: thisConnector}, false},
	}

	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			authorization := NewConnectorAuthorizationDomain(testCase.inspection)

			assert.Equal(t, testCase.expectedGrant, authorization.IsGrantedTo(thisConnector))
		})
	}
}

func TestConnectorAuthorizationDomain_ThisConnectorsAddressWithATrailingSlashIsStillTheSameConnector(t *testing.T) {
	authorization := NewConnectorAuthorizationDomain(
		ConnectorAuthorizationInspectionVo{IsActive: true, Audience: thisConnector})

	assert.True(t, authorization.IsGrantedTo(thisConnector+"/"))
}

func TestConnectorAuthorizationDomain_AVerdictIsRememberedForAMinuteAtMostAndNeverPastTheExpiry(t *testing.T) {
	testCases := []struct {
		name                    string
		inspection              ConnectorAuthorizationInspectionVo
		expectedRememberedUntil time.Time
	}{
		{"expires much later", ConnectorAuthorizationInspectionVo{IsActive: true, ExpiresAt: judgedAt.Add(15 * time.Minute)},
			judgedAt.Add(time.Minute)},
		{"expires after twenty seconds", ConnectorAuthorizationInspectionVo{IsActive: true, ExpiresAt: judgedAt.Add(20 * time.Second)},
			judgedAt.Add(20 * time.Second)},
		{"an inactive verdict", ConnectorAuthorizationInspectionVo{IsActive: false},
			judgedAt.Add(15 * time.Second)},
	}

	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			authorization := NewConnectorAuthorizationDomain(testCase.inspection)

			assert.Equal(t, testCase.inspection.IsActive, authorization.IsActive())
			assert.Equal(t, testCase.expectedRememberedUntil, authorization.RememberedUntil(judgedAt))
		})
	}
}

func TestConnectorAuthorizationDomain_ACountingAuthorizationSaysWhoseItIsAndUntilWhen(t *testing.T) {
	authorizationDto := NewConnectorAuthorizationDomain(ConnectorAuthorizationInspectionVo{
		IsActive: true, Subject: "42", Audience: thisConnector, ExpiresAt: judgedAt,
	}).ToDto()

	assert.Equal(t, "42", authorizationDto.Subject)
	assert.Equal(t, judgedAt, authorizationDto.ExpiresAt)
}
