package operatorsecurity

import (
	"crypto/rand"
	"crypto/sha256"
	"sync"
	"time"
)

const (
	idleLimit     = 30 * time.Minute
	absoluteLimit = 8 * time.Hour
	loginTTL      = 5 * time.Minute
	maxSessions   = 128
	maxChallenges = 128
	loginBurst    = 5
	loginRefill   = 3 * time.Second
)

// Principal identifies an authenticated Control Plane operator.
type Principal struct{ ID string }

type contextKey struct{}

type session struct {
	principal Principal
	csrf      string
	idle      time.Time
	absolute  time.Time
}

type challenge struct {
	token  string
	expiry time.Time
}

type sessions struct {
	mu       sync.Mutex
	active   map[[32]byte]session
	pending  map[[32]byte]challenge
	budgetAt time.Time
	budget   int
	hashes   chan struct{}
}

func newSessions() *sessions {
	return &sessions{
		active:  make(map[[32]byte]session),
		pending: make(map[[32]byte]challenge),
		budget:  loginBurst,
		hashes:  make(chan struct{}, 2),
	}
}

func secret() string {
	var value [32]byte
	// crypto/rand.Read is fail-stop upon an operating system RNG error in Go 1.25.
	rand.Read(value[:])
	return encoding.EncodeToString(value[:])
}

func identifier(value string) [32]byte { return sha256.Sum256([]byte(value)) }

func (s *sessions) cleanup(now time.Time) {
	for id, session := range s.active {
		if !now.Before(session.idle) || !now.Before(session.absolute) {
			delete(s.active, id)
		}
	}
	for id, challenge := range s.pending {
		if !now.Before(challenge.expiry) {
			delete(s.pending, id)
		}
	}
}

func (s *sessions) newChallenge(previous string, now time.Time) (string, string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.cleanup(now)
	if previous != "" {
		delete(s.pending, identifier(previous))
	}
	if len(s.pending) >= maxChallenges {
		var oldestID [32]byte
		var oldest time.Time
		for id, item := range s.pending {
			if oldest.IsZero() || item.expiry.Before(oldest) {
				oldestID, oldest = id, item.expiry
			}
		}
		delete(s.pending, oldestID)
	}
	id, token := secret(), secret()
	s.pending[identifier(id)] = challenge{token, now.Add(loginTTL)}
	return id, token
}

func (s *sessions) consume(id, token string, now time.Time) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.cleanup(now)
	key := identifier(id)
	previous, ok := s.pending[key]
	if !ok || !sameSecret(previous.token, token) {
		return false
	}
	delete(s.pending, key)
	return true
}

func (s *sessions) reserveHash(now time.Time) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.budgetAt.IsZero() {
		s.budgetAt = now
	}
	if refill := int(now.Sub(s.budgetAt) / loginRefill); refill > 0 {
		s.budget = min(loginBurst, s.budget+refill)
		s.budgetAt = s.budgetAt.Add(time.Duration(refill) * loginRefill)
	}
	if s.budget == 0 {
		return false
	}
	select {
	case s.hashes <- struct{}{}:
		s.budget--
		return true
	default:
		return false
	}
}

func (s *sessions) create(previous string, now time.Time) (string, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.cleanup(now)
	if previous != "" {
		delete(s.active, identifier(previous))
	}
	if len(s.active) >= maxSessions {
		return "", false
	}
	token := secret()
	s.active[identifier(token)] = session{Principal{"operator"}, secret(), now.Add(idleLimit), now.Add(absoluteLimit)}
	return token, true
}

func (s *sessions) authorize(id, csrf string, mutating bool, now time.Time) (session, bool, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.cleanup(now)
	key := identifier(id)
	entry, ok := s.active[key]
	if !ok {
		return session{}, false, false
	}
	if mutating {
		if !sameSecret(entry.csrf, csrf) {
			return entry, true, false
		}
		entry.idle = now.Add(idleLimit)
		s.active[key] = entry
	}
	return entry, true, true
}

func (s *sessions) revoke(id string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	delete(s.active, identifier(id))
}
