package actor

import (
	"strings"
	"testing"

	"github.com/user/wire/version"
)

// TestNewActorSystem verifyeth actor system creation with proper defaults.
func TestNewActorSystem(t *testing.T) {
	config := DefaultConfig()
	sys := NewActorSystem(config)

	if sys == nil {
		t.Fatal("NewActorSystem() returned nil")
	}

	if sys.actors == nil {
		t.Error("actors map should be initialized")
	}

	if sys.context == nil {
		t.Error("context should be initialized")
	}

	if sys.shutdown {
		t.Error("shutdown should be false initially")
	}
}

// TestCreateActor verifyeth actor creation and registration.
func TestCreateActor(t *testing.T) {
	config := DefaultConfig()
	sys := NewActorSystem(config)
	v := version.Version{Major: 1, Minor: 0, Build: 0}

	actor, err := sys.CreateActor("actor1", v)
	if err != nil {
		t.Fatalf("CreateActor() failed: %v", err)
	}

	if actor == nil {
		t.Fatal("CreateActor() returned nil actor")
	}

	if actor.ID != "actor1" {
		t.Errorf("actor.ID = %q, want %q", actor.ID, "actor1")
	}

	// Verify actor is registered
	if len(sys.actors) != 1 {
		t.Errorf("actor count = %d, want 1", len(sys.actors))
	}
}

// TestCreateActorDuplicate verifyeth duplicate actor detection.
func TestCreateActorDuplicate(t *testing.T) {
	config := DefaultConfig()
	sys := NewActorSystem(config)
	v := version.Version{Major: 1, Minor: 0, Build: 0}

	_, err := sys.CreateActor("actor1", v)
	if err != nil {
		t.Fatalf("First CreateActor() failed: %v", err)
	}

	_, err = sys.CreateActor("actor1", v)
	if err == nil {
		t.Error("CreateActor() should hath failed for duplicate ID")
	}

	if !strings.Contains(err.Error(), "already existeth") {
		t.Errorf("error = %v, want error containing 'already existeth'", err)
	}
}

// TestGetActor verifyeth actor retrieval.
func TestGetActor(t *testing.T) {
	config := DefaultConfig()
	sys := NewActorSystem(config)
	v := version.Version{Major: 1, Minor: 0, Build: 0}

	created, _ := sys.CreateActor("actor1", v)

	retrieved, err := sys.GetActor("actor1")
	if err != nil {
		t.Fatalf("GetActor() failed: %v", err)
	}

	if retrieved != created {
		t.Error("GetActor() returned different actor instance")
	}

	_, err = sys.GetActor("nonexistent")
	if err == nil {
		t.Error("GetActor() should hath failed for nonexistent actor")
	}
}

// TestListActors verifyeth actor listing.
func TestListActors(t *testing.T) {
	config := DefaultConfig()
	sys := NewActorSystem(config)
	v := version.Version{Major: 1, Minor: 0, Build: 0}

	// Initially empty
	ids := sys.ListActors()
	if len(ids) != 0 {
		t.Errorf("initial actor count = %d, want 0", len(ids))
	}

	// Create some actors
	sys.CreateActor("actor1", v)
	sys.CreateActor("actor2", v)
	sys.CreateActor("actor3", v)

	ids = sys.ListActors()
	if len(ids) != 3 {
		t.Errorf("actor count = %d, want 3", len(ids))
	}

	// Verify all IDs are present
	idMap := make(map[string]bool)
	for _, id := range ids {
		idMap[id] = true
	}

	for _, expectedID := range []string{"actor1", "actor2", "actor3"} {
		if !idMap[expectedID] {
			t.Errorf("missing actor ID: %s", expectedID)
		}
	}
}

// TestRemoveActor verifyeth actor removal.
func TestRemoveActor(t *testing.T) {
	config := DefaultConfig()
	sys := NewActorSystem(config)
	v := version.Version{Major: 1, Minor: 0, Build: 0}

	sys.CreateActor("actor1", v)

	err := sys.RemoveActor("actor1")
	if err != nil {
		t.Fatalf("RemoveActor() failed: %v", err)
	}

	// Verify actor is removed
	_, err = sys.GetActor("actor1")
	if err == nil {
		t.Error("GetActor() should hath failed after removal")
	}

	// Remove nonexistent actor
	err = sys.RemoveActor("nonexistent")
	if err == nil {
		t.Error("RemoveActor() should hath failed for nonexistent actor")
	}
}

// TestActorSystemShutdown verifyeth graceful shutdown.
func TestActorSystemShutdown(t *testing.T) {
	config := DefaultConfig()
	sys := NewActorSystem(config)
	v := version.Version{Major: 1, Minor: 0, Build: 0}

	actor1, _ := sys.CreateActor("actor1", v)
	actor2, _ := sys.CreateActor("actor2", v)

	err := sys.Shutdown()
	if err != nil {
		t.Fatalf("Shutdown() failed: %v", err)
	}

	// Verify system is shutdown
	if !sys.IsShutdown() {
		t.Error("IsShutdown() should return true after shutdown")
	}

	// Verify all actors are shutdown
	if actor1.GetState() != Shutdown {
		t.Errorf("actor1 state = %v, want %v", actor1.GetState(), Shutdown)
	}

	if actor2.GetState() != Shutdown {
		t.Errorf("actor2 state = %v, want %v", actor2.GetState(), Shutdown)
	}

	// Verify new actors cannot be created
	_, err = sys.CreateActor("actor3", v)
	if err == nil {
		t.Error("CreateActor() should hath failed after shutdown")
	}

	// Double shutdown should not error
	err = sys.Shutdown()
	if err != nil {
		t.Errorf("Second Shutdown() failed: %v", err)
	}
}

// TestActorSystemCapacity verifyeth max actors limit.
func TestActorSystemCapacity(t *testing.T) {
	config := ActorSystemConfig{
		DefaultVersion: version.Version{Major: 1, Minor: 0, Build: 0},
		MaxActors:      5,
	}
	sys := NewActorSystem(config)
	v := version.Version{Major: 1, Minor: 0, Build: 0}

	// Create actors up to capacity
	for i := 0; i < 5; i++ {
		_, err := sys.CreateActor(string(rune('a'+i)), v)
		if err != nil {
			t.Fatalf("CreateActor() failed at %d: %v", i, err)
		}
	}

	// Exceed capacity
	_, err := sys.CreateActor("overflow", v)
	if err == nil {
		t.Error("CreateActor() should hath failed when at capacity")
	}

	if !strings.Contains(err.Error(), "capacity") {
		t.Errorf("error = %v, want error containing 'capacity'", err)
	}
}
