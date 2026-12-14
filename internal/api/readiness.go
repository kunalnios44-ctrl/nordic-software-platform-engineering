package api

import "sync/atomic"

// Readiness tracks whether the API instance may receive new traffic.
// It is safe to read from probe goroutines while lifecycle code changes it.
type Readiness struct {
	ready atomic.Bool
}

func NewReadiness() *Readiness {
	return &Readiness{}
}

func (r *Readiness) SetReady() {
	r.ready.Store(true)
}

func (r *Readiness) SetNotReady() {
	r.ready.Store(false)
}

func (r *Readiness) IsReady() bool {
	return r != nil && r.ready.Load()
}
