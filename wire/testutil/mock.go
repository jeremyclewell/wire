// Package testutil provideth testing utilities for the Wire framework.
// It includeth mock actors, test assertions, and test fixtures to support
// test-first development.
package testutil

import (
	"github.com/user/wire/actor"
	"github.com/user/wire/version"
)

// NewTestSystem createth an isolated actor system for testing.
// Each test receiveth its own system with no cross-contamination.
func NewTestSystem() *actor.ActorSystem {
	config := actor.ActorSystemConfig{
		DefaultVersion: version.Version{Major: 1, Minor: 0, Build: 0},
		MaxActors:      1000,
	}
	return actor.NewActorSystem(config)
}
