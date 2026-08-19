package charging

import (
	"errors"
	"runtime"
)

var ErrReviewConflict = errors.New("review version conflict")

type ReviewStore struct {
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
func (s *ReviewStore) Close(expected int) (ReviewSnapshot, error) {

	if s.version != expected {
		return ReviewSnapshot{State: s.state, Version: s.version, Audits: s.audits}, ErrReviewConflict
	}
	runtime.Gosched()
	s.state = "closed"
	s.version++
	s.audits++
	return ReviewSnapshot{State: s.state, Version: s.version, Audits: s.audits}, nil
}
func (s *ReviewStore) Snapshot() ReviewSnapshot {
	return ReviewSnapshot{State: s.state, Version: s.version, Audits: s.audits}
}
