package memory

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

func (v *verdictBucket) find(
	fingerprint [sha256.Size]byte,
	now time.Time,
) (connectorauthorization.ConnectorAuthorizationDomain, bool) {
	element, isRemembered := v.entries[fingerprint]
	if !isRemembered {
		return connectorauthorization.ConnectorAuthorizationDomain{}, false
	}

	remembered := element.Value.(rememberedVerdict)
	if !now.Before(remembered.rememberedUntil) {
		return connectorauthorization.ConnectorAuthorizationDomain{}, false
	}

	return remembered.verdict, true
}

func (v *verdictBucket) save(entry rememberedVerdict) {
	if existing, isRemembered := v.entries[entry.fingerprint]; isRemembered {
		existing.Value = entry
		v.order.MoveToBack(existing)
		return
	}

	element := v.order.PushBack(entry)
	v.entries[entry.fingerprint] = element

	for v.order.Len() > v.capacity {
		oldest := v.order.Front()
		v.order.Remove(oldest)
		delete(v.entries, oldest.Value.(rememberedVerdict).fingerprint)
	}
}

func (v *verdictBucket) delete(fingerprint [sha256.Size]byte) {
	if existing, isRemembered := v.entries[fingerprint]; isRemembered {
		v.order.Remove(existing)
		delete(v.entries, fingerprint)
	}
}

// ConnectorAuthorizationVerdictRepository remembers verdicts in this process. The key is the SHA-256 of the token, so
// the token itself is never held. Active and inactive verdicts are kept apart and each has its own limit, so a flood of
// invalid tokens cannot push out the valid ones.
type ConnectorAuthorizationVerdictRepository struct {
	guard            sync.RWMutex
	activeVerdicts   verdictBucket
	inactiveVerdicts verdictBucket
}

// NewConnectorAuthorizationVerdictRepository starts with no verdict remembered.
func NewConnectorAuthorizationVerdictRepository() *ConnectorAuthorizationVerdictRepository {
	return &ConnectorAuthorizationVerdictRepository{
		activeVerdicts:   newVerdictBucket(activeVerdictCapacity),
		inactiveVerdicts: newVerdictBucket(inactiveVerdictCapacity),
	}
}

// Find returns false when no verdict is remembered, or not any more at this time.
func (c *ConnectorAuthorizationVerdictRepository) Find(
	accessToken string,
	now time.Time,
) (connectorauthorization.ConnectorAuthorizationDomain, bool) {
	fingerprint := sha256.Sum256([]byte(accessToken))

	c.guard.RLock()
	defer c.guard.RUnlock()

	if verdict, isFound := c.activeVerdicts.find(fingerprint, now); isFound {
		return verdict, true
	}

	return c.inactiveVerdicts.find(fingerprint, now)
}

// Save takes the place of an earlier verdict on the same token, also when that one was the opposite.
func (c *ConnectorAuthorizationVerdictRepository) Save(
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

	c.guard.Lock()
	defer c.guard.Unlock()

	if verdict.IsActive() {
		c.inactiveVerdicts.delete(fingerprint)
		c.activeVerdicts.save(entry)
		return
	}

	c.activeVerdicts.delete(fingerprint)
	c.inactiveVerdicts.save(entry)
}
