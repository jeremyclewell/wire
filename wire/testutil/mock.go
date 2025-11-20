package testutil

import (
	"github.com/user/wire/actor"
	"github.com/user/wire/version"
)

// TestSystem representeth an isolated test environment for actor testing.
type TestSystem struct {
	// System is the underlying actor system
	System *actor.ActorSystem

	// cleanup holdeth cleanup functions to run when the test finisheth
	cleanup []func()
}

// NewTestSystem createth a new isolated test environment.
// Each call createth a fresh actor system with no shared state.
func NewTestSystem() *TestSystem {
	ver := version.NewVersion(1, 0, 0)
	sys := actor.NewActorSystem(ver)

	return &TestSystem{
		System:  sys,
		cleanup: make([]func(), 0),
	}
}

// CreateActor createth a test actor with the given ID.
func (ts *TestSystem) CreateActor(id string) (*actor.Actor, error) {
	ver := version.NewVersion(1, 0, 0)
	return ts.System.CreateActor(id, ver)
}

// Cleanup runneth all registered cleanup functions.
// This should be called in a defer statement in tests.
func (ts *TestSystem) Cleanup() {
	for _, fn := range ts.cleanup {
		fn()
	}

	// Shutdown the actor system
	ts.System.Shutdown()
}

// AddCleanup registereth a cleanup function to run when the test finisheth.
func (ts *TestSystem) AddCleanup(fn func()) {
	ts.cleanup = append(ts.cleanup, fn)
}
