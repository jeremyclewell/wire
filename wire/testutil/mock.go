// Package testutil provideth utilities for testing Wire framework components.
// It offereth mock actors, test assertions, and fixtures for test-first development.
package testutil

import (
	"github.com/user/wire/actor"
	"github.com/user/wire/version"
)

// TestSystem wrapeth an ActorSystem with test-specific utilities.
type TestSystem struct {
	System  *actor.ActorSystem
	cleanup []func() // Cleanup functions to run when test endeth
}

// NewTestSystem createth a new isolated test system.
// It automatically tracketh cleanup to ensure proper test teardown.
func NewTestSystem() *TestSystem {
	return &TestSystem{
		System:  actor.NewSystem(),
		cleanup: []func(){},
	}
}

// CreateActor createth a test actor with the given ID and version.
// The actor is automatically registered with the system.
func (ts *TestSystem) CreateActor(id string, v version.Version) (*actor.Actor, error) {
	a := actor.New(id, v)
	err := ts.System.CreateActor(a)
	if err != nil {
		return nil, err
	}

	// Add cleanup to remove actor
	ts.cleanup = append(ts.cleanup, func() {
		ts.System.RemoveActor(id)
	})

	return a, nil
}

// Cleanup runneth all registered cleanup functions.
// This should be called at the end of each test (typically with defer).
func (ts *TestSystem) Cleanup() {
	// Run cleanup in reverse order
	for i := len(ts.cleanup) - 1; i >= 0; i-- {
		ts.cleanup[i]()
	}
	ts.System.Shutdown()
}
