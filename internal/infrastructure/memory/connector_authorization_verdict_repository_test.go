package memory

import (
	"strconv"
	"sync"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"

	"github.com/CodeMachine0121/go-trading-mcp/internal/connectorauthorization"
)

var savedAt = time.Date(2026, 9, 27, 12, 0, 0, 0, time.UTC)

func aLiveVerdict() connectorauthorization.ConnectorAuthorizationDomain {
	return connectorauthorization.NewConnectorAuthorizationDomain(connectorauthorization.ConnectorAuthorizationInspectionVo{
		IsActive: true, Subject: "42", ExpiresAt: savedAt.Add(15 * time.Minute)})
}

func TestConnectorAuthorizationVerdictRepository_AVerdictIsFoundOnlyUntilItsTimeRunsOut(t *testing.T) {
	testCases := []struct {
		name          string
		askedAt       time.Time
		expectedFound bool
	}{
		{"after thirty seconds", savedAt.Add(30 * time.Second), true},
		{"after exactly a minute", savedAt.Add(time.Minute), false},
	}

	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			repository := NewConnectorAuthorizationVerdictRepository()
			repository.Save("token-a", aLiveVerdict(), savedAt)

			found, isFound := repository.Find("token-a", testCase.askedAt)

			assert.Equal(t, testCase.expectedFound, isFound)
			if testCase.expectedFound {
				assert.Equal(t, "42", found.ToDto().Subject)
			}
		})
	}
}

func TestConnectorAuthorizationVerdictRepository_AVerdictBelongsOnlyToTheTokenItWasMadeAbout(t *testing.T) {
	repository := NewConnectorAuthorizationVerdictRepository()
	repository.Save("token-a", aLiveVerdict(), savedAt)

	_, isFound := repository.Find("token-b", savedAt)

	assert.False(t, isFound)
}

func TestConnectorAuthorizationVerdictRepository_SavingAgainAfterOthersRanOutKeepsTheFreshOne(t *testing.T) {
	repository := NewConnectorAuthorizationVerdictRepository()
	repository.Save("token-a", aLiveVerdict(), savedAt)
	repository.Save("token-b", aLiveVerdict(), savedAt.Add(2*time.Minute))

	_, isStaleFound := repository.Find("token-a", savedAt.Add(2*time.Minute))
	_, isFreshFound := repository.Find("token-b", savedAt.Add(2*time.Minute))

	assert.False(t, isStaleFound)
	assert.True(t, isFreshFound)
}

func TestConnectorAuthorizationVerdictRepository_RanOutVerdictsStayUnfoundWhetherOrNotManyAreRemembered(t *testing.T) {
	testCases := []struct {
		name            string
		rememberedCount int
	}{
		{"only a few", 3},
		{"more than it can hold", 10_001},
	}

	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			repository := NewConnectorAuthorizationVerdictRepository()
			for index := range testCase.rememberedCount {
				repository.Save("stale-"+strconv.Itoa(index), aLiveVerdict(), savedAt)
			}
			askedAt := savedAt.Add(2 * time.Minute)
			repository.Save("fresh", aLiveVerdict(), askedAt)

			_, isFirstStaleFound := repository.Find("stale-0", askedAt)
			_, isLastStaleFound := repository.Find("stale-"+strconv.Itoa(testCase.rememberedCount-1), askedAt)
			_, isFreshFound := repository.Find("fresh", askedAt)

			assert.False(t, isFirstStaleFound)
			assert.False(t, isLastStaleFound)
			assert.True(t, isFreshFound)
		})
	}
}

func TestConnectorAuthorizationVerdictRepository_InvalidTokenFloodIsBoundedAndNeverEvictsActiveVerdicts(t *testing.T) {
	repository := NewConnectorAuthorizationVerdictRepository()
	inactiveVerdict := connectorauthorization.NewConnectorAuthorizationDomain(connectorauthorization.ConnectorAuthorizationInspectionVo{IsActive: false})

	const activeCount = 50
	for index := range activeCount {
		repository.Save("active-"+strconv.Itoa(index), aLiveVerdict(), savedAt)
	}

	const inactiveFloodCount = 2_500
	for index := range inactiveFloodCount {
		repository.Save("invalid-"+strconv.Itoa(index), inactiveVerdict, savedAt)
	}

	askedAt := savedAt.Add(5 * time.Second)
	for index := range activeCount {
		found, isFound := repository.Find("active-"+strconv.Itoa(index), askedAt)
		assert.True(t, isFound, "active verdict #%d must survive an invalid-token flood", index)
		assert.Equal(t, "42", found.ToDto().Subject)
	}

	// The oldest inactive entries beyond the 2,000 cap must have been evicted.
	_, isOldestInvalidFound := repository.Find("invalid-0", askedAt)
	_, isRecentInvalidFound := repository.Find("invalid-"+strconv.Itoa(inactiveFloodCount-1), askedAt)
	assert.False(t, isOldestInvalidFound)
	assert.True(t, isRecentInvalidFound)

	// Inactive verdicts expire after 15 seconds.
	_, isExpiredInvalidFound := repository.Find("invalid-"+strconv.Itoa(inactiveFloodCount-1), savedAt.Add(15*time.Second))
	assert.False(t, isExpiredInvalidFound)
}

func TestConnectorAuthorizationVerdictRepository_ReplacingAVerdictAcrossBucketsDoesNotLeaveAStaleCopyBehind(t *testing.T) {
	repository := NewConnectorAuthorizationVerdictRepository()
	inactiveVerdict := connectorauthorization.NewConnectorAuthorizationDomain(connectorauthorization.ConnectorAuthorizationInspectionVo{IsActive: false})

	repository.Save("token-x", aLiveVerdict(), savedAt)
	repository.Save("token-x", inactiveVerdict, savedAt.Add(time.Second))

	found, isFound := repository.Find("token-x", savedAt.Add(2*time.Second))
	assert.True(t, isFound)
	assert.False(t, found.IsActive())
}

func TestConnectorAuthorizationVerdictRepository_ConcurrentFindAndSaveAreRaceFree(t *testing.T) {
	repository := NewConnectorAuthorizationVerdictRepository()
	inactiveVerdict := connectorauthorization.NewConnectorAuthorizationDomain(connectorauthorization.ConnectorAuthorizationInspectionVo{IsActive: false})

	var group sync.WaitGroup
	for worker := range 12 {
		group.Add(1)
		go func(id int) {
			defer group.Done()
			for step := range 200 {
				token := "token-" + strconv.Itoa((id*31+step)%100)
				switch step % 3 {
				case 0:
					repository.Save(token, aLiveVerdict(), savedAt)
				case 1:
					repository.Save(token, inactiveVerdict, savedAt)
				default:
					_, _ = repository.Find(token, savedAt.Add(5*time.Second))
				}
			}
		}(worker)
	}

	group.Wait()
}
