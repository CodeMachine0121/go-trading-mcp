package persistence

import (
	"container/list"
	"crypto/sha256"
	"sync"
	"time"

	"github.com/CodeMachine0121/go-trading-mcp/internal/connectorauthorization"
)

const (
	activeVerdictCapacity   = 10_000
	inactiveVerdictCapacity = 2_000
)

type rememberedVerdict struct {
	fingerprint     [sha256.Size]byte
	verdict         connectorauthorization.ConnectorAuthorizationDomain
	rememberedUntil time.Time
}

type verdictBucket struct {
	capacity int
	order    *list.List
	entries  map[[sha256.Size]byte]*list.Element
}

func newVerdictBucket(capacity int) verdictBucket {
	return verdictBucket{
		capacity: capacity,
		order:    list.New(),
		entries:  make(map[[sha256.Size]byte]*list.Element),
	}
}

func (verdictBucket *verdictBucket) find(
	fingerprint [sha256.Size]byte,
	now time.Time,
) (connectorauthorization.ConnectorAuthorizationDomain, bool) {
	element, isRemembered := verdictBucket.entries[fingerprint]
	if !isRemembered {
		return connectorauthorization.ConnectorAuthorizationDomain{}, false
	}

	remembered := element.Value.(rememberedVerdict)
	if !now.Before(remembered.rememberedUntil) {
		return connectorauthorization.ConnectorAuthorizationDomain{}, false
	}

	return remembered.verdict, true
}

func (verdictBucket *verdictBucket) save(entry rememberedVerdict) {
	if existing, isRemembered := verdictBucket.entries[entry.fingerprint]; isRemembered {
		existing.Value = entry
		verdictBucket.order.MoveToBack(existing)
		return
	}

	element := verdictBucket.order.PushBack(entry)
	verdictBucket.entries[entry.fingerprint] = element

	for verdictBucket.order.Len() > verdictBucket.capacity {
		oldest := verdictBucket.order.Front()
		verdictBucket.order.Remove(oldest)
		delete(verdictBucket.entries, oldest.Value.(rememberedVerdict).fingerprint)
	}
}

func (verdictBucket *verdictBucket) delete(fingerprint [sha256.Size]byte) {
	if existing, isRemembered := verdictBucket.entries[fingerprint]; isRemembered {
		verdictBucket.order.Remove(existing)
		delete(verdictBucket.entries, fingerprint)
	}
}

// Keyed by SHA-256 so the token itself is never held. Active and inactive verdicts live
// in separate O(1) bounded buckets so an invalid-token flood cannot evict valid users.
type ConnectorAuthorizationVerdictRepository struct {
	guard            sync.RWMutex
	activeVerdicts   verdictBucket
	inactiveVerdicts verdictBucket
}

func NewConnectorAuthorizationVerdictRepository() *ConnectorAuthorizationVerdictRepository {
	return &ConnectorAuthorizationVerdictRepository{
		activeVerdicts:   newVerdictBucket(activeVerdictCapacity),
		inactiveVerdicts: newVerdictBucket(inactiveVerdictCapacity),
	}
}

func (connectorAuthorizationVerdictRepository *ConnectorAuthorizationVerdictRepository) Find(
	accessToken string,
	now time.Time,
) (connectorauthorization.ConnectorAuthorizationDomain, bool) {
	fingerprint := sha256.Sum256([]byte(accessToken))

	connectorAuthorizationVerdictRepository.guard.RLock()
	defer connectorAuthorizationVerdictRepository.guard.RUnlock()

	if verdict, isFound := connectorAuthorizationVerdictRepository.activeVerdicts.find(fingerprint, now); isFound {
		return verdict, true
	}

	return connectorAuthorizationVerdictRepository.inactiveVerdicts.find(fingerprint, now)
}

func (connectorAuthorizationVerdictRepository *ConnectorAuthorizationVerdictRepository) Save(
	accessToken string,
	verdict connectorauthorization.ConnectorAuthorizationDomain,
	now time.Time,
) {
	fingerprint := sha256.Sum256([]byte(accessToken))
	entry := rememberedVerdict{
		fingerprint:     fingerprint,
		verdict:         verdict,
		rememberedUntil: verdict.RememberedUntil(now),
	}

	connectorAuthorizationVerdictRepository.guard.Lock()
	defer connectorAuthorizationVerdictRepository.guard.Unlock()

	if verdict.IsActive() {
		connectorAuthorizationVerdictRepository.inactiveVerdicts.delete(fingerprint)
		connectorAuthorizationVerdictRepository.activeVerdicts.save(entry)
		return
	}

	connectorAuthorizationVerdictRepository.activeVerdicts.delete(fingerprint)
	connectorAuthorizationVerdictRepository.inactiveVerdicts.save(entry)
}
