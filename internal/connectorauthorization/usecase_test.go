package connectorauthorization_test

import (
	"context"
	"sync"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"

	"github.com/CodeMachine0121/go-trading-mcp/internal/connectorauthorization"
	"github.com/CodeMachine0121/go-trading-mcp/internal/domainerror"
	"github.com/CodeMachine0121/go-trading-mcp/internal/infrastructure/memory"
)

const jamesAccessToken = "james-token"

var firstCallAt = time.Date(2026, 9, 27, 12, 0, 0, 0, time.UTC)

type gatekeeper struct {
	connectorAuthorization *connectorauthorization.ConnectorAuthorizationUseCase
	tradingService         *connectorauthorization.MockConnectorAuthorizationProxy
	now                    *time.Time
}

func newGatekeeper(t *testing.T) *gatekeeper {
	t.Helper()

	connectorAuthorizationProxy := connectorauthorization.NewMockConnectorAuthorizationProxy(t)
	now := firstCallAt

	return &gatekeeper{
		connectorAuthorization: connectorauthorization.NewConnectorAuthorizationUseCase(
			connectorAuthorizationProxy,
			memory.NewConnectorAuthorizationVerdictRepository(),
			func() time.Time { return now },
			protectedResourceURL,
		),
		tradingService: connectorAuthorizationProxy,
		now:            &now,
	}
}

func (g *gatekeeper) verify() error {
	_, err := g.connectorAuthorization.VerifyConnectorAuthorization(
		context.Background(), jamesAccessToken)

	return err
}

func (g *gatekeeper) later(elapsed time.Duration) {
	*g.now = firstCallAt.Add(elapsed)
}

func judgedLive(audience string, expiresAt time.Time) connectorauthorization.ConnectorAuthorizationInspectionVo {
	return connectorauthorization.ConnectorAuthorizationInspectionVo{
		IsActive: true, Subject: "42", Audience: audience, ExpiresAt: expiresAt}
}

func TestAConnectorAuthorizationIsLetInOnlyWhenTheTradingServiceSaysItCountsHere(t *testing.T) {
	testCases := []struct {
		name          string
		inspection    connectorauthorization.ConnectorAuthorizationInspectionVo
		expectedError error
	}{
		{"有效且發給這個外掛", judgedLive(protectedResourceURL, firstCallAt.Add(15*time.Minute)), nil},
		{"只差結尾斜線", judgedLive(protectedResourceURL+"/", firstCallAt.Add(15*time.Minute)), nil},
		{"發給別的服務", judgedLive("https://elsewhere.example.com/mcp", firstCallAt.Add(15*time.Minute)),
			connectorauthorization.ErrConnectorAuthorizationRejected},
		{"交易服務判定失效", connectorauthorization.ConnectorAuthorizationInspectionVo{IsActive: false},
			connectorauthorization.ErrConnectorAuthorizationRejected},
	}

	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			gatekeeper := newGatekeeper(t)
			gatekeeper.tradingService.EXPECT().
				Inspect(mock.Anything, jamesAccessToken).
				Return(testCase.inspection, nil).Once()

			err := gatekeeper.verify()

			if testCase.expectedError == nil {
				assert.NoError(t, err)
			} else {
				assert.ErrorIs(t, err, testCase.expectedError)
			}
		})
	}
}

func TestALetInAuthorizationSaysWhoseItIs(t *testing.T) {
	gatekeeper := newGatekeeper(t)
	gatekeeper.tradingService.EXPECT().
		Inspect(mock.Anything, jamesAccessToken).
		Return(judgedLive(protectedResourceURL, firstCallAt.Add(15*time.Minute)), nil).Once()

	authorizationDto, err := gatekeeper.connectorAuthorization.VerifyConnectorAuthorization(
		context.Background(), jamesAccessToken)

	require.NoError(t, err)
	assert.Equal(t, "42", authorizationDto.Subject)
	assert.Equal(t, firstCallAt.Add(15*time.Minute), authorizationDto.ExpiresAt)
}

func TestATradingServiceThatCannotBeReachedIsNotToldAsARejectedAuthorization(t *testing.T) {
	gatekeeper := newGatekeeper(t)
	gatekeeper.tradingService.EXPECT().
		Inspect(mock.Anything, jamesAccessToken).
		Return(connectorauthorization.ConnectorAuthorizationInspectionVo{}, domainerror.ErrTradingServiceUnreachable).Once()

	err := gatekeeper.verify()

	assert.ErrorIs(t, err, domainerror.ErrTradingServiceUnreachable)
	assert.NotErrorIs(t, err, connectorauthorization.ErrConnectorAuthorizationRejected)
}

func TestTheSameAuthorizationIsAskedAboutAgainOnlyOnceItsJudgementRunsOut(t *testing.T) {
	testCases := []struct {
		name               string
		expiresAt          time.Time
		secondCallAfter    time.Duration
		expectedAskedTimes int
	}{
		{"三十秒後再來", firstCallAt.Add(15 * time.Minute), 30 * time.Second, 1},
		{"滿一分鐘再來", firstCallAt.Add(15 * time.Minute), time.Minute, 2},
		{"二十秒後到期、二十五秒後再來", firstCallAt.Add(20 * time.Second), 25 * time.Second, 2},
	}

	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			gatekeeper := newGatekeeper(t)
			gatekeeper.tradingService.EXPECT().
				Inspect(mock.Anything, jamesAccessToken).
				Return(judgedLive(protectedResourceURL, testCase.expiresAt), nil).
				Times(testCase.expectedAskedTimes)

			require.NoError(t, gatekeeper.verify())
			gatekeeper.later(testCase.secondCallAfter)
			_ = gatekeeper.verify()
		})
	}
}

func TestNotBeingAbleToAskIsNeverRemembered(t *testing.T) {
	testCases := []struct {
		name           string
		transientError error
	}{
		{"連不到交易服務", domainerror.ErrTradingServiceUnreachable},
		{"等待交易服務回覆逾時", domainerror.ErrTradingServiceTimedOut},
	}

	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			gatekeeper := newGatekeeper(t)
			mock.InOrder(
				gatekeeper.tradingService.EXPECT().
					Inspect(mock.Anything, jamesAccessToken).
					Return(connectorauthorization.ConnectorAuthorizationInspectionVo{}, testCase.transientError).Once(),
				gatekeeper.tradingService.EXPECT().
					Inspect(mock.Anything, jamesAccessToken).
					Return(judgedLive(protectedResourceURL, firstCallAt.Add(15*time.Minute)), nil).Once(),
			)

			assert.ErrorIs(t, gatekeeper.verify(), testCase.transientError)
			gatekeeper.later(time.Second)
			assert.NoError(t, gatekeeper.verify())
		})
	}
}

func TestConcurrentCacheMissesCoalesceIntoASingleIntrospection(t *testing.T) {
	const callers = 16

	gatekeeper := newGatekeeper(t)
	inspectionStarted := make(chan struct{})
	releaseInspection := make(chan struct{})

	gatekeeper.tradingService.EXPECT().
		Inspect(mock.Anything, jamesAccessToken).
		RunAndReturn(func(_ context.Context, _ string) (connectorauthorization.ConnectorAuthorizationInspectionVo, error) {
			close(inspectionStarted)
			<-releaseInspection
			return judgedLive(protectedResourceURL, firstCallAt.Add(15*time.Minute)), nil
		}).Once()

	results := make([]error, callers)
	subjects := make([]string, callers)
	var group sync.WaitGroup
	for index := range callers {
		group.Add(1)
		go func(slot int) {
			defer group.Done()
			authorizationDto, err := gatekeeper.connectorAuthorization.
				VerifyConnectorAuthorization(context.Background(), jamesAccessToken)
			results[slot] = err
			subjects[slot] = authorizationDto.Subject
		}(index)
	}

	<-inspectionStarted
	// Give sibling goroutines a brief moment to join the in-flight singleflight call.
	time.Sleep(30 * time.Millisecond)
	close(releaseInspection)
	group.Wait()

	for index := range callers {
		assert.NoError(t, results[index])
		assert.Equal(t, "42", subjects[index])
	}
}

func TestOneCanceledCallerDoesNotAbortSiblingCallersSharingIntrospection(t *testing.T) {
	gatekeeper := newGatekeeper(t)
	inspectionStarted := make(chan struct{})
	releaseInspection := make(chan struct{})

	gatekeeper.tradingService.EXPECT().
		Inspect(mock.Anything, jamesAccessToken).
		RunAndReturn(func(ctx context.Context, _ string) (connectorauthorization.ConnectorAuthorizationInspectionVo, error) {
			close(inspectionStarted)
			<-releaseInspection
			if ctx.Err() != nil {
				return connectorauthorization.ConnectorAuthorizationInspectionVo{}, ctx.Err()
			}
			return judgedLive(protectedResourceURL, firstCallAt.Add(15*time.Minute)), nil
		}).Once()

	canceledCtx, cancelFirst := context.WithCancel(context.Background())
	firstDone := make(chan error, 1)
	go func() {
		_, err := gatekeeper.connectorAuthorization.VerifyConnectorAuthorization(canceledCtx, jamesAccessToken)
		firstDone <- err
	}()

	<-inspectionStarted

	siblingDone := make(chan error, 1)
	go func() {
		_, err := gatekeeper.connectorAuthorization.VerifyConnectorAuthorization(context.Background(), jamesAccessToken)
		siblingDone <- err
	}()

	// Let the sibling join the same singleflight key before canceling the first caller.
	time.Sleep(30 * time.Millisecond)
	cancelFirst()

	assert.ErrorIs(t, <-firstDone, context.Canceled)

	close(releaseInspection)
	assert.NoError(t, <-siblingDone)
}
