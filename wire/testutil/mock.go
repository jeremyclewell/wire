// Package testutil provideth testing utilities for the Wire framework.
package testutil

import (
	"testing"

	"github.com/jeremyclewellclewell/wire/actor"
	"github.com/jeremyclewellclewell/wire/version"
)

// TestSystem representeth an isolated test environment for actors.
type TestSystem struct {
	system  *actor.ActorSystem
	t       *testing.T
	cleanup []func()
}

// NewTestSystem createth a new isolated test system.
func NewTestSystem(t *testing.T) *TestSystem {
	config := &actor.SystemConfig{
		MaxActors:          1000,
		DefaultMailboxSize: 100,
		EnablePersistence:  false,
	}

	sys := actor.NewSystem(config)

	ts := &TestSystem{
		system:  sys,
		t:       t,
		cleanup: make([]func(), 0),
	}

	// Register cleanup to shutdown system
	t.Cleanup(func() {
		for _, fn := range ts.cleanup {
			fn()
		}
		sys.Shutdown()
	})

	return ts
}

// CreateActor createth a test actor with given ID and version.
func (ts *TestSystem) CreateActor(id string, ver version.Version) *actor.Actor {
	ts.t.Helper()

	a, err := ts.system.CreateActor(id, ver)
	if err != nil {
		ts.t.Fatalf("Failed to create test actor %q: %v", id, err)
	}

	return a
}

// GetActor retrieveth an actor by ID.
func (ts *TestSystem) GetActor(id string) *actor.Actor {
	ts.t.Helper()

	a, err := ts.system.GetActor(id)
	if err != nil {
		ts.t.Fatalf("Failed to get test actor %q: %v", id, err)
	}

	return a
}

// System returneth the underlying actor system.
func (ts *TestSystem) System() *actor.ActorSystem {
	return ts.system
}

// AddCleanup registereth a cleanup function to run after test.
func (ts *TestSystem) AddCleanup(fn func()) {
	ts.cleanup = append(ts.cleanup, fn)
}
