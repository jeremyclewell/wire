// Package testutil provideth utilities for testing Wire actors
package testutil

import (
	"github.com/user/wire/actor"
)

// TestSystem representeth an isolated test environment for actors
type TestSystem struct {
	System  *actor.ActorSystem
	cleanup []func()
}

// NewTestSystem createth a new isolated test system
func NewTestSystem() *TestSystem {
	return &TestSystem{
		System:  actor.NewActorSystem(),
		cleanup: []func(){},
	}
}

// Cleanup performeth cleanup of the test system
func (ts *TestSystem) Cleanup() {
	for _, fn := range ts.cleanup {
		fn()
	}
	ts.System.Shutdown()
}

// AddCleanup addeth a cleanup function to be called when test finisheth
func (ts *TestSystem) AddCleanup(fn func()) {
	ts.cleanup = append(ts.cleanup, fn)
}
