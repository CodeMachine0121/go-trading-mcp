package connectorauthorization_test

import (
	"context"
	"sync"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.uber.org/mock/gomock"

	"github.com/CodeMachine0121/go-trading-mcp/internal/connectorauthorization"
	"github.com/CodeMachine0121/go-trading-mcp/internal/domain/interface/mocks"
	"github.com/CodeMachine0121/go-trading-mcp/internal/domainerror"
	"github.com/CodeMachine0121/go-trading-mcp/internal/infrastructure/persistence"
)

const jamesAccessToken = "james-token"

var firstCallAt = time.Date(2026, 9, 27, 12, 0, 0, 0, time.UTC)

type gatekeeper struct {
	connectorAuthorization *connectorauthorization.ConnectorAuthorizationApplication
	tradingService         *mocks.MockITradingServiceProxy
	now                    *time.Time
}

func newGatekeeper(t *testing.T) *gatekeeper {
	t.Helper()

	controller := gomock.NewController(t)
	tradingServiceProxy := mocks.NewMockITradingServiceProxy(controller)
	now := firstCallAt
	clock := connectorauthorization.NewMockClock(controller)
	clock.EXPECT().Now().DoAndReturn(func() time.Time { return now }).AnyTimes()

	return &gatekeeper{
		connectorAuthorization: connectorauthorization.NewConnectorAuthorizationApplication(
			connectorauthorization.NewConnectorAuthorizationService(
				tradingServiceProxy,
				persistence.NewConnectorAuthorizationVerdictRepository(),
				clock,
				protectedResourceUrl,
			)),
		tradingService: tradingServiceProxy,
		now:            &now,
	}
}

func (gatekeeper *gatekeeper) verify() error {
	_, verificationError := gatekeeper.connectorAuthorization.VerifyConnectorAuthorization(
		context.Background(), jamesAccessToken)

	return verificationError
}

func (gatekeeper *gatekeeper) later(elapsed time.Duration) {
	*gatekeeper.now = firstCallAt.Add(elapsed)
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
		{"有效且發給這個外掛", judgedLive(protectedResourceUrl, firstCallAt.Add(15*time.Minute)), nil},
		{"只差結尾斜線", judgedLive(protectedResourceUrl+"/", firstCallAt.Add(15*time.Minute)), nil},
		{"發給別的服務", judgedLive("https://elsewhere.example.com/mcp", firstCallAt.Add(15*time.Minute)),
			connectorauthorization.ErrConnectorAuthorizationRejected},
		{"交易服務判定失效", connectorauthorization.ConnectorAuthorizationInspectionVo{IsActive: false},
			connectorauthorization.ErrConnectorAuthorizationRejected},
	}

	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			gatekeeper := newGatekeeper(t)
			gatekeeper.tradingService.EXPECT().
				InspectConnectorAuthorization(gomock.Any(), jamesAccessToken).
				Return(testCase.inspection, nil)

			verificationError := gatekeeper.verify()

			if testCase.expectedError == nil {
				assert.NoError(t, verificationError)
			} else {
				assert.ErrorIs(t, verificationError, testCase.expectedError)
			}
		})
	}
}

func TestALetInAuthorizationSaysWhoseItIs(t *testing.T) {
	gatekeeper := newGatekeeper(t)
	gatekeeper.tradingService.EXPECT().
		InspectConnectorAuthorization(gomock.Any(), jamesAccessToken).
		Return(judgedLive(protectedResourceUrl, firstCallAt.Add(15*time.Minute)), nil)

	authorizationDto, verificationError := gatekeeper.connectorAuthorization.VerifyConnectorAuthorization(
		context.Background(), jamesAccessToken)

	require.NoError(t, verificationError)
	assert.Equal(t, "42", authorizationDto.Subject)
	assert.Equal(t, firstCallAt.Add(15*time.Minute), authorizationDto.ExpiresAt)
}

func TestATradingServiceThatCannotBeReachedIsNotToldAsARejectedAuthorization(t *testing.T) {
	gatekeeper := newGatekeeper(t)
	gatekeeper.tradingService.EXPECT().
		InspectConnectorAuthorization(gomock.Any(), jamesAccessToken).
		Return(connectorauthorization.ConnectorAuthorizationInspectionVo{}, domainerror.ErrTradingServiceUnreachable)

	verificationError := gatekeeper.verify()

	assert.ErrorIs(t, verificationError, domainerror.ErrTradingServiceUnreachable)
	assert.NotErrorIs(t, verificationError, connectorauthorization.ErrConnectorAuthorizationRejected)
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
				InspectConnectorAuthorization(gomock.Any(), jamesAccessToken).
				Return(judgedLive(protectedResourceUrl, testCase.expiresAt), nil).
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
			gomock.InOrder(
				gatekeeper.tradingService.EXPECT().
					InspectConnectorAuthorization(gomock.Any(), jamesAccessToken).
					Return(connectorauthorization.ConnectorAuthorizationInspectionVo{}, testCase.transientError),
				gatekeeper.tradingService.EXPECT().
					InspectConnectorAuthorization(gomock.Any(), jamesAccessToken).
					Return(judgedLive(protectedResourceUrl, firstCallAt.Add(15*time.Minute)), nil),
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
		InspectConnectorAuthorization(gomock.Any(), jamesAccessToken).
		DoAndReturn(func(_ context.Context, _ string) (connectorauthorization.ConnectorAuthorizationInspectionVo, error) {
			close(inspectionStarted)
			<-releaseInspection
			return judgedLive(protectedResourceUrl, firstCallAt.Add(15*time.Minute)), nil
		}).
		Times(1)

	results := make([]error, callers)
	subjects := make([]string, callers)
	var group sync.WaitGroup
	for index := range callers {
		group.Add(1)
		go func(slot int) {
			defer group.Done()
			authorizationDto, verificationError := gatekeeper.connectorAuthorization.
				VerifyConnectorAuthorization(context.Background(), jamesAccessToken)
			results[slot] = verificationError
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
		InspectConnectorAuthorization(gomock.Any(), jamesAccessToken).
		DoAndReturn(func(ctx context.Context, _ string) (connectorauthorization.ConnectorAuthorizationInspectionVo, error) {
			close(inspectionStarted)
			<-releaseInspection
			if ctx.Err() != nil {
				return connectorauthorization.ConnectorAuthorizationInspectionVo{}, ctx.Err()
			}
			return judgedLive(protectedResourceUrl, firstCallAt.Add(15*time.Minute)), nil
		}).
		Times(1)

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
