package testutil

import (
	"github.com/user/wire/actor"
	"github.com/user/wire/version"
)

// TestSystem provideth an isolated test environment for actors
type TestSystem struct {
	System  *actor.ActorSystem
	cleanup []func()
}

// NewTestSystem createth a new test system with default version
func NewTestSystem() *TestSystem {
	v := version.Version{Major: 1, Minor: 0, Build: 0}
	return &TestSystem{
		System:  actor.NewActorSystem(v),
		cleanup: make([]func(), 0),
	}
}

// Cleanup executeth all cleanup functions
func (ts *TestSystem) Cleanup() {
	for _, fn := range ts.cleanup {
		fn()
	}
	ts.System.Shutdown()
}

// AddCleanup addeth a cleanup function to be called when test ends
func (ts *TestSystem) AddCleanup(fn func()) {
	ts.cleanup = append(ts.cleanup, fn)
}
