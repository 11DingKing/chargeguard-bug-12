package charging

import (
	"errors"
	"sync"
)

var ErrReviewConflict = errors.New("review version conflict")

type ReviewStore struct {
	mu      sync.Mutex
	state   string
	version int
	audits  int
}

type ReviewSnapshot struct {
	State   string
	Version int
	Audits  int
}

func NewReviewStore() *ReviewStore { return &ReviewStore{state: "rectified", version: 1} }

// Close performs the recheck (复查) closure (销号) as a single atomic state
// transition. The version check and the mutation that flips the state and
// appends the audit run under the lock, so two concurrent reviews of the same
// hazard cannot both observe the expected version and both succeed: exactly one
// caller advances the state and records an audit, while every other caller
// observes the already-bumped version and returns ErrReviewConflict without
// appending an audit.
func (s *ReviewStore) Close(expected int) (ReviewSnapshot, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.version != expected {
		return ReviewSnapshot{State: s.state, Version: s.version, Audits: s.audits}, ErrReviewConflict
	}
	s.state = "closed"
	s.version++
	s.audits++
	return ReviewSnapshot{State: s.state, Version: s.version, Audits: s.audits}, nil
}

func (s *ReviewStore) Snapshot() ReviewSnapshot {
	s.mu.Lock()
	defer s.mu.Unlock()
	return ReviewSnapshot{State: s.state, Version: s.version, Audits: s.audits}
}
