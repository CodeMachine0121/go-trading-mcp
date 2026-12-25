package connectorauthorization

import (
	"context"
	"sync"
	"testing"
	"testing/synctest"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"

	"github.com/CodeMachine0121/go-trading-mcp/internal/domainerror"
)

const (
	jamesAccessToken = "james-token"

	// lookupsPerInspection is how often the memory is asked for one verdict it does not have: by the caller, and again
	// when the inspection begins.
	lookupsPerInspection = 2
)

var firstCallAt = time.Date(2026, 9, 27, 12, 0, 0, 0, time.UTC)

type gatekeeper struct {
	connectorAuthorization *ConnectorAuthorizationUseCase
	tradingService         *MockConnectorAuthorizationProxy
	rememberedVerdicts     *MockConnectorAuthorizationVerdictRepository
	now                    *time.Time
}

func newGatekeeper(t *testing.T) *gatekeeper {
	t.Helper()

	connectorAuthorizationProxy := NewMockConnectorAuthorizationProxy(t)
	connectorAuthorizationVerdictRepository := NewMockConnectorAuthorizationVerdictRepository(t)
	now := firstCallAt

	return &gatekeeper{
		connectorAuthorization: NewConnectorAuthorizationUseCase(
			connectorAuthorizationProxy,
			connectorAuthorizationVerdictRepository,
			func() time.Time { return now },
			protectedResourceURL,
		),
		tradingService:     connectorAuthorizationProxy,
		rememberedVerdicts: connectorAuthorizationVerdictRepository,
		now:                &now,
	}
}

// remembersNoVerdict fails the test unless the memory is asked exactly this often; it never knows the authorization.
func (g *gatekeeper) remembersNoVerdict(lookups int) {
	g.rememberedVerdicts.EXPECT().
		Find(jamesAccessToken, mock.Anything).
		Return(ConnectorAuthorizationDomain{}, false).
		Times(lookups)
}

// expectsToRemember fails the test unless the verdict is remembered exactly once, as of this moment.
func (g *gatekeeper) expectsToRemember(inspection ConnectorAuthorizationInspectionVo, now time.Time) {
	g.rememberedVerdicts.EXPECT().
		Save(jamesAccessToken, NewConnectorAuthorizationDomain(inspection), now).
		Once()
}

// verify gives up after callTimeLimit: a mock that refuses a call ends the inspection without a verdict.
func (g *gatekeeper) verify() error {
	ctx, stopWaiting := context.WithTimeout(context.Background(), callTimeLimit)
	defer stopWaiting()

	_, err := g.connectorAuthorization.VerifyConnectorAuthorization(ctx, jamesAccessToken)

	return err
}

func (g *gatekeeper) later(elapsed time.Duration) {
	*g.now = firstCallAt.Add(elapsed)
}

func judgedLive(audience string, expiresAt time.Time) ConnectorAuthorizationInspectionVo {
	return ConnectorAuthorizationInspectionVo{
		IsActive: true, Subject: "42", Audience: audience, ExpiresAt: expiresAt}
}

func TestConnectorAuthorizationUseCase_AConnectorAuthorizationIsLetInOnlyWhenTheTradingServiceSaysItCountsHere(t *testing.T) {
	testCases := []struct {
		name          string
		inspection    ConnectorAuthorizationInspectionVo
		expectedError error
	}{
		{"active and granted to this connector", judgedLive(protectedResourceURL, firstCallAt.Add(15*time.Minute)), nil},
		{"differs only by a trailing slash", judgedLive(protectedResourceURL+"/", firstCallAt.Add(15*time.Minute)), nil},
		{"granted to another service", judgedLive("https://elsewhere.example.com/mcp", firstCallAt.Add(15*time.Minute)),
			ErrConnectorAuthorizationRejected},
		{"no longer active", ConnectorAuthorizationInspectionVo{IsActive: false},
			ErrConnectorAuthorizationRejected},
	}

	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			gatekeeper := newGatekeeper(t)
			gatekeeper.remembersNoVerdict(lookupsPerInspection)
			gatekeeper.expectsToRemember(testCase.inspection, firstCallAt)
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

func TestConnectorAuthorizationUseCase_ALetInAuthorizationSaysWhoseItIs(t *testing.T) {
	gatekeeper := newGatekeeper(t)
	gatekeeper.remembersNoVerdict(lookupsPerInspection)
	gatekeeper.expectsToRemember(judgedLive(protectedResourceURL, firstCallAt.Add(15*time.Minute)), firstCallAt)
	gatekeeper.tradingService.EXPECT().
		Inspect(mock.Anything, jamesAccessToken).
		Return(judgedLive(protectedResourceURL, firstCallAt.Add(15*time.Minute)), nil).Once()

	ctx, stopWaiting := context.WithTimeout(t.Context(), callTimeLimit)
	defer stopWaiting()

	authorizationDto, err := gatekeeper.connectorAuthorization.VerifyConnectorAuthorization(ctx, jamesAccessToken)

	require.NoError(t, err)
	assert.Equal(t, "42", authorizationDto.Subject)
	assert.Equal(t, firstCallAt.Add(15*time.Minute), authorizationDto.ExpiresAt)
}

func TestConnectorAuthorizationUseCase_ATradingServiceThatCannotBeReachedIsNotToldAsARejectedAuthorization(t *testing.T) {
	gatekeeper := newGatekeeper(t)
	gatekeeper.remembersNoVerdict(lookupsPerInspection)
	gatekeeper.tradingService.EXPECT().
		Inspect(mock.Anything, jamesAccessToken).
		Return(ConnectorAuthorizationInspectionVo{}, domainerror.ErrTradingServiceUnreachable).Once()

	err := gatekeeper.verify()

	assert.ErrorIs(t, err, domainerror.ErrTradingServiceUnreachable)
	assert.NotErrorIs(t, err, ErrConnectorAuthorizationRejected)
}

func TestConnectorAuthorizationUseCase_UsesARememberedVerdictWithoutAsking(t *testing.T) {
	tests := []struct {
		name          string
		remembered    ConnectorAuthorizationInspectionVo
		expectedError error
	}{
		{name: "Success: an authorization that counts here", remembered: judgedLive(protectedResourceURL, firstCallAt.Add(15*time.Minute))},
		{name: "Failure: an authorization that is not active", remembered: ConnectorAuthorizationInspectionVo{},
			expectedError: ErrConnectorAuthorizationRejected},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// The trading service expects no call.
			gatekeeper := newGatekeeper(t)
			gatekeeper.rememberedVerdicts.EXPECT().
				Find(jamesAccessToken, firstCallAt).
				Return(NewConnectorAuthorizationDomain(tt.remembered), true).Once()

			assert.ErrorIs(t, gatekeeper.verify(), tt.expectedError)
		})
	}
}

// Between looking and asking, an inspection started by somebody else may have ended.
func TestConnectorAuthorizationUseCase_UsesAVerdictThatArrivedWhileItWasAboutToAsk(t *testing.T) {
	// The trading service expects no call.
	gatekeeper := newGatekeeper(t)
	mock.InOrder(
		gatekeeper.rememberedVerdicts.EXPECT().
			Find(jamesAccessToken, firstCallAt).
			Return(ConnectorAuthorizationDomain{}, false).Once(),
		gatekeeper.rememberedVerdicts.EXPECT().
			Find(jamesAccessToken, firstCallAt).
			Return(NewConnectorAuthorizationDomain(
				judgedLive(protectedResourceURL, firstCallAt.Add(15*time.Minute))), true).Once(),
	)

	assert.NoError(t, gatekeeper.verify())
}

func TestConnectorAuthorizationUseCase_NotBeingAbleToAskIsNeverRemembered(t *testing.T) {
	testCases := []struct {
		name           string
		transientError error
	}{
		{"the trading service cannot be reached", domainerror.ErrTradingServiceUnreachable},
		{"the trading service timed out", domainerror.ErrTradingServiceTimedOut},
	}

	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			gatekeeper := newGatekeeper(t)
			gatekeeper.remembersNoVerdict(2 * lookupsPerInspection)
			// Only the answer that came the second time.
			gatekeeper.expectsToRemember(judgedLive(protectedResourceURL, firstCallAt.Add(15*time.Minute)), firstCallAt.Add(time.Second))
			mock.InOrder(
				gatekeeper.tradingService.EXPECT().
					Inspect(mock.Anything, jamesAccessToken).
					Return(ConnectorAuthorizationInspectionVo{}, testCase.transientError).Once(),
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

func TestConnectorAuthorizationUseCase_ConcurrentCacheMissesCoalesceIntoASingleIntrospection(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		const callers = 16

		gatekeeper := newGatekeeper(t)
		// Every caller looks, and so does the one inspection.
		gatekeeper.remembersNoVerdict(callers + 1)
		gatekeeper.expectsToRemember(judgedLive(protectedResourceURL, firstCallAt.Add(15*time.Minute)), firstCallAt)
		inspectionStarted := make(chan struct{})
		releaseInspection := make(chan struct{})

		gatekeeper.tradingService.EXPECT().
			Inspect(mock.Anything, jamesAccessToken).
			RunAndReturn(func(_ context.Context, _ string) (ConnectorAuthorizationInspectionVo, error) {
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
		// Every caller is now waiting for the one inspection.
		synctest.Wait()
		close(releaseInspection)
		group.Wait()

		for index := range callers {
			assert.NoError(t, results[index])
			assert.Equal(t, "42", subjects[index])
		}
	})
}

func TestConnectorAuthorizationUseCase_OneCanceledCallerDoesNotAbortSiblingCallersSharingIntrospection(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		gatekeeper := newGatekeeper(t)
		// Both callers look, and so does the one inspection.
		gatekeeper.remembersNoVerdict(3)
		gatekeeper.expectsToRemember(judgedLive(protectedResourceURL, firstCallAt.Add(15*time.Minute)), firstCallAt)
		inspectionStarted := make(chan struct{})
		releaseInspection := make(chan struct{})

		gatekeeper.tradingService.EXPECT().
			Inspect(mock.Anything, jamesAccessToken).
			RunAndReturn(func(ctx context.Context, _ string) (ConnectorAuthorizationInspectionVo, error) {
				close(inspectionStarted)
				<-releaseInspection
				if ctx.Err() != nil {
					return ConnectorAuthorizationInspectionVo{}, ctx.Err()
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

		// The sibling is now waiting for the same inspection.
		synctest.Wait()
		cancelFirst()

		assert.ErrorIs(t, <-firstDone, context.Canceled)

		close(releaseInspection)
		assert.NoError(t, <-siblingDone)
	})
}
