package actor

import (
	"testing"

	"github.com/user/wire/version"
)

// TestNewActorSystem testeth actor system creation.
func TestNewActorSystem(t *testing.T) {
	v := version.New(1, 0, 0)
	sys := NewActorSystem(v)

	if sys == nil {
		t.Fatal("NewActorSystem() should not return nil")
	}

	if sys.actors == nil {
		t.Error("actors map should be initialized")
	}

	if sys.ctx == nil {
		t.Error("context should be initialized")
	}

	if sys.cancel == nil {
		t.Error("cancel func should be initialized")
	}

	if !sys.version.Equal(v) {
		t.Errorf("version = %v, want %v", sys.version, v)
	}

	if sys.ActorCount() != 0 {
		t.Errorf("initial actor count = %d, want 0", sys.ActorCount())
	}
}

// TestCreateActor testeth actor creation in the system.
func TestCreateActor(t *testing.T) {
	v := version.New(1, 0, 0)
	sys := NewActorSystem(v)

	actor, err := sys.CreateActor("test-actor", v)
	if err != nil {
		t.Fatalf("CreateActor() failed: %v", err)
	}

	if actor == nil {
		t.Fatal("CreateActor() should not return nil actor")
	}

	if actor.ID != "test-actor" {
		t.Errorf("actor ID = %v, want test-actor", actor.ID)
	}

	if sys.ActorCount() != 1 {
		t.Errorf("actor count = %d, want 1", sys.ActorCount())
	}
}

// TestCreateDuplicateActor testeth that duplicate actor IDs are rejected.
func TestCreateDuplicateActor(t *testing.T) {
	v := version.New(1, 0, 0)
	sys := NewActorSystem(v)

	_, err := sys.CreateActor("test-actor", v)
	if err != nil {
		t.Fatalf("First CreateActor() failed: %v", err)
	}

	// Try to create actor with same ID
	_, err = sys.CreateActor("test-actor", v)
	if err == nil {
		t.Error("CreateActor() should fail for duplicate ID")
	}

	if sys.ActorCount() != 1 {
		t.Errorf("actor count = %d, want 1", sys.ActorCount())
	}
}

// TestGetActor testeth actor retrieval.
func TestGetActor(t *testing.T) {
	v := version.New(1, 0, 0)
	sys := NewActorSystem(v)

	created, err := sys.CreateActor("test-actor", v)
	if err != nil {
		t.Fatalf("CreateActor() failed: %v", err)
	}

	retrieved, err := sys.GetActor("test-actor")
	if err != nil {
		t.Fatalf("GetActor() failed: %v", err)
	}

	if retrieved.ID != created.ID {
		t.Errorf("retrieved actor ID = %v, want %v", retrieved.ID, created.ID)
	}

	// Try to get non-existent actor
	_, err = sys.GetActor("nonexistent")
	if err == nil {
		t.Error("GetActor() should fail for non-existent actor")
	}
}

// TestListActors testeth actor listing.
func TestListActors(t *testing.T) {
	v := version.New(1, 0, 0)
	sys := NewActorSystem(v)

	// Initially empty
	ids := sys.ListActors()
	if len(ids) != 0 {
		t.Errorf("initial ListActors() length = %d, want 0", len(ids))
	}

	// Create some actors
	sys.CreateActor("actor1", v)
	sys.CreateActor("actor2", v)
	sys.CreateActor("actor3", v)

	ids = sys.ListActors()
	if len(ids) != 3 {
		t.Errorf("ListActors() length = %d, want 3", len(ids))
	}

	// Verify all IDs are present
	idMap := make(map[string]bool)
	for _, id := range ids {
		idMap[id] = true
	}

	expectedIDs := []string{"actor1", "actor2", "actor3"}
	for _, expected := range expectedIDs {
		if !idMap[expected] {
			t.Errorf("ListActors() missing expected ID: %s", expected)
		}
	}
}

// TestRemoveActor testeth actor removal.
func TestRemoveActor(t *testing.T) {
	v := version.New(1, 0, 0)
	sys := NewActorSystem(v)

	sys.CreateActor("test-actor", v)

	if sys.ActorCount() != 1 {
		t.Fatalf("actor count before removal = %d, want 1", sys.ActorCount())
	}

	err := sys.RemoveActor("test-actor")
	if err != nil {
		t.Fatalf("RemoveActor() failed: %v", err)
	}

	if sys.ActorCount() != 0 {
		t.Errorf("actor count after removal = %d, want 0", sys.ActorCount())
	}

	// Try to remove non-existent actor
	err = sys.RemoveActor("nonexistent")
	if err == nil {
		t.Error("RemoveActor() should fail for non-existent actor")
	}
}

// TestShutdown testeth system shutdown.
func TestShutdown(t *testing.T) {
	v := version.New(1, 0, 0)
	sys := NewActorSystem(v)

	// Create multiple actors
	sys.CreateActor("actor1", v)
	sys.CreateActor("actor2", v)
	sys.CreateActor("actor3", v)

	if sys.ActorCount() != 3 {
		t.Fatalf("actor count before shutdown = %d, want 3", sys.ActorCount())
	}

	err := sys.Shutdown()
	if err != nil {
		t.Fatalf("Shutdown() failed: %v", err)
	}

	if sys.ActorCount() != 0 {
		t.Errorf("actor count after shutdown = %d, want 0", sys.ActorCount())
	}

	// Verify system context is cancelled
	select {
	case <-sys.ctx.Done():
		// Context properly cancelled
	default:
		t.Error("system context should be cancelled after Shutdown()")
	}
}

// TestConfig testeth system configuration.
func TestConfig(t *testing.T) {
	v := version.New(1, 0, 0)
	sys := NewActorSystem(v)

	// Set config values
	sys.SetConfig("key1", "value1")
	sys.SetConfig("key2", 42)
	sys.SetConfig("key3", true)

	// Get config values
	val, ok := sys.GetConfig("key1")
	if !ok {
		t.Error("GetConfig(key1) should exist")
	}
	if val != "value1" {
		t.Errorf("GetConfig(key1) = %v, want value1", val)
	}

	val, ok = sys.GetConfig("key2")
	if !ok {
		t.Error("GetConfig(key2) should exist")
	}
	if val != 42 {
		t.Errorf("GetConfig(key2) = %v, want 42", val)
	}

	val, ok = sys.GetConfig("key3")
	if !ok {
		t.Error("GetConfig(key3) should exist")
	}
	if val != true {
		t.Errorf("GetConfig(key3) = %v, want true", val)
	}

	// Get non-existent config
	_, ok = sys.GetConfig("nonexistent")
	if ok {
		t.Error("GetConfig(nonexistent) should not exist")
	}
}

// TestActorCount testeth actor count tracking.
func TestActorCount(t *testing.T) {
	v := version.New(1, 0, 0)
	sys := NewActorSystem(v)

	if count := sys.ActorCount(); count != 0 {
		t.Errorf("initial ActorCount() = %d, want 0", count)
	}

	sys.CreateActor("actor1", v)
	if count := sys.ActorCount(); count != 1 {
		t.Errorf("ActorCount() after 1 creation = %d, want 1", count)
	}

	sys.CreateActor("actor2", v)
	if count := sys.ActorCount(); count != 2 {
		t.Errorf("ActorCount() after 2 creations = %d, want 2", count)
	}

	sys.RemoveActor("actor1")
	if count := sys.ActorCount(); count != 1 {
		t.Errorf("ActorCount() after removal = %d, want 1", count)
	}

	sys.Shutdown()
	if count := sys.ActorCount(); count != 0 {
		t.Errorf("ActorCount() after shutdown = %d, want 0", count)
	}
}
