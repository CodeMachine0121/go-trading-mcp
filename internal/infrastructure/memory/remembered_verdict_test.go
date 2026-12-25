package memory

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"

	"github.com/CodeMachine0121/go-trading-mcp/internal/connectorauthorization"
)

func TestConnectorAuthorizationVerdictRepository_TheSameAuthorizationIsAskedAboutAgainOnlyOnceItsVerdictRunsOut(t *testing.T) {
	const (
		accessToken          = "james-token"
		protectedResourceURL = "https://trading-mcp.example.com/mcp"
	)
	testCases := []struct {
		name               string
		expiresAt          time.Time
		secondCallAfter    time.Duration
		expectedAskedTimes int
	}{
		{"三十秒後再來", savedAt.Add(15 * time.Minute), 30 * time.Second, 1},
		{"滿一分鐘再來", savedAt.Add(15 * time.Minute), time.Minute, 2},
		{"二十秒後到期、二十五秒後再來", savedAt.Add(20 * time.Second), 25 * time.Second, 2},
	}

	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			now := savedAt
			tradingService := connectorauthorization.NewMockConnectorAuthorizationProxy(t)
			tradingService.EXPECT().
				Inspect(mock.Anything, accessToken).
				Return(connectorauthorization.ConnectorAuthorizationInspectionVo{
					IsActive: true, Subject: "42", Audience: protectedResourceURL, ExpiresAt: testCase.expiresAt}, nil).
				Times(testCase.expectedAskedTimes)
			useCase := connectorauthorization.NewConnectorAuthorizationUseCase(tradingService,
				NewConnectorAuthorizationVerdictRepository(), func() time.Time { return now }, protectedResourceURL)

			_, err := useCase.VerifyConnectorAuthorization(context.Background(), accessToken)
			require.NoError(t, err)
			now = now.Add(testCase.secondCallAfter)
			_, err = useCase.VerifyConnectorAuthorization(context.Background(), accessToken)

			require.NoError(t, err)
		})
	}
}
