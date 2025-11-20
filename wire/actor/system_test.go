package actor

import (
	"fmt"
	"testing"

	"github.com/wire-framework/wire/version"
)

func TestNewSystem(t *testing.T) {
	tests := []struct {
		name    string
		config  SystemConfig
		wantErr bool
	}{
		{
			name: "valid config",
			config: SystemConfig{
				Name:            "test-system",
				DefaultProtocol: version.New(1, 0, 0),
			},
			wantErr: false,
		},
		{
			name: "empty name",
			config: SystemConfig{
				Name: "",
			},
			wantErr: true,
		},
		{
			name: "default protocol",
			config: SystemConfig{
				Name: "test-system",
			},
			wantErr: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			sys, err := NewSystem(tt.config)
			if (err != nil) != tt.wantErr {
				t.Errorf("NewSystem() error = %v, wantErr %v", err, tt.wantErr)
				return
			}

			if !tt.wantErr {
				if sys == nil {
					t.Fatal("NewSystem() returned nil system without error")
				}
				if sys.config.Name != tt.config.Name {
					t.Errorf("Name = %v, want %v", sys.config.Name, tt.config.Name)
				}
				if sys.Context() == nil {
					t.Error("Context should be initialized")
				}
				if sys.ActorCount() != 0 {
					t.Errorf("Initial actor count = %v, want 0", sys.ActorCount())
				}
			}
		})
	}
}

func TestSystem_CreateActor(t *testing.T) {
	sys, err := NewSystem(SystemConfig{
		Name:            "test-system",
		DefaultProtocol: version.New(1, 0, 0),
	})
	if err != nil {
		t.Fatalf("NewSystem() failed: %v", err)
	}

	tests := []struct {
		name    string
		cfg     Config
		wantErr bool
	}{
		{
			name: "valid actor",
			cfg: Config{
				ID:      "actor1",
				Version: version.New(1, 0, 0),
			},
			wantErr: false,
		},
		{
			name: "duplicate ID",
			cfg: Config{
				ID:      "actor1",
				Version: version.New(1, 0, 0),
			},
			wantErr: true,
		},
		{
			name: "empty ID",
			cfg: Config{
				ID: "",
			},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			actor, err := sys.CreateActor(tt.cfg)
			if (err != nil) != tt.wantErr {
				t.Errorf("CreateActor() error = %v, wantErr %v", err, tt.wantErr)
				return
			}

			if !tt.wantErr {
				if actor == nil {
					t.Fatal("CreateActor() returned nil actor without error")
				}
				if actor.ID != tt.cfg.ID {
					t.Errorf("Actor ID = %v, want %v", actor.ID, tt.cfg.ID)
				}
				if actor.State() != Created {
					t.Errorf("Actor state = %v, want Created", actor.State())
				}
			}
		})
	}
}

func TestSystem_GetActor(t *testing.T) {
	sys, err := NewSystem(SystemConfig{
		Name:            "test-system",
		DefaultProtocol: version.New(1, 0, 0),
	})
	if err != nil {
		t.Fatalf("NewSystem() failed: %v", err)
	}

	// Create an actor
	actor1, err := sys.CreateActor(Config{
		ID:      "actor1",
		Version: version.New(1, 0, 0),
	})
	if err != nil {
		t.Fatalf("CreateActor() failed: %v", err)
	}

	tests := []struct {
		name    string
		id      string
		wantErr bool
	}{
		{
			name:    "existing actor",
			id:      "actor1",
			wantErr: false,
		},
		{
			name:    "non-existent actor",
			id:      "nonexistent",
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			actor, err := sys.GetActor(tt.id)
			if (err != nil) != tt.wantErr {
				t.Errorf("GetActor() error = %v, wantErr %v", err, tt.wantErr)
				return
			}

			if !tt.wantErr {
				if actor == nil {
					t.Fatal("GetActor() returned nil actor without error")
				}
				if actor.ID != tt.id {
					t.Errorf("Actor ID = %v, want %v", actor.ID, tt.id)
				}
				if actor != actor1 {
					t.Error("GetActor() should return the same actor instance")
				}
			}
		})
	}
}

func TestSystem_ListActors(t *testing.T) {
	sys, err := NewSystem(SystemConfig{
		Name:            "test-system",
		DefaultProtocol: version.New(1, 0, 0),
	})
	if err != nil {
		t.Fatalf("NewSystem() failed: %v", err)
	}

	// Initially should be empty
	actors := sys.ListActors()
	if len(actors) != 0 {
		t.Errorf("Initial ListActors() count = %v, want 0", len(actors))
	}

	// Create actors
	_, err = sys.CreateActor(Config{ID: "actor1", Version: version.New(1, 0, 0)})
	if err != nil {
		t.Fatalf("CreateActor(actor1) failed: %v", err)
	}

	_, err = sys.CreateActor(Config{ID: "actor2", Version: version.New(1, 0, 0)})
	if err != nil {
		t.Fatalf("CreateActor(actor2) failed: %v", err)
	}

	actors = sys.ListActors()
	if len(actors) != 2 {
		t.Errorf("ListActors() count = %v, want 2", len(actors))
	}

	// Verify actor IDs
	ids := make(map[string]bool)
	for _, actor := range actors {
		ids[actor.ID] = true
	}
	if !ids["actor1"] || !ids["actor2"] {
		t.Error("ListActors() should return both actor1 and actor2")
	}
}

func TestSystem_RemoveActor(t *testing.T) {
	sys, err := NewSystem(SystemConfig{
		Name:            "test-system",
		DefaultProtocol: version.New(1, 0, 0),
	})
	if err != nil {
		t.Fatalf("NewSystem() failed: %v", err)
	}

	// Create an actor
	_, err = sys.CreateActor(Config{ID: "actor1", Version: version.New(1, 0, 0)})
	if err != nil {
		t.Fatalf("CreateActor() failed: %v", err)
	}

	if sys.ActorCount() != 1 {
		t.Errorf("Actor count before remove = %v, want 1", sys.ActorCount())
	}

	// Remove the actor
	err = sys.RemoveActor("actor1")
	if err != nil {
		t.Errorf("RemoveActor() error = %v, want nil", err)
	}

	if sys.ActorCount() != 0 {
		t.Errorf("Actor count after remove = %v, want 0", sys.ActorCount())
	}

	// Try to get removed actor
	_, err = sys.GetActor("actor1")
	if err == nil {
		t.Error("GetActor() should return error for removed actor")
	}

	// Try to remove non-existent actor
	err = sys.RemoveActor("nonexistent")
	if err == nil {
		t.Error("RemoveActor() should return error for non-existent actor")
	}
}

func TestSystem_ActorCount(t *testing.T) {
	sys, err := NewSystem(SystemConfig{
		Name:            "test-system",
		DefaultProtocol: version.New(1, 0, 0),
	})
	if err != nil {
		t.Fatalf("NewSystem() failed: %v", err)
	}

	// Initial count
	if count := sys.ActorCount(); count != 0 {
		t.Errorf("Initial ActorCount() = %v, want 0", count)
	}

	// Create actors
	for i := 1; i <= 5; i++ {
		_, err := sys.CreateActor(Config{
			ID:      fmt.Sprintf("actor%d", i),
			Version: version.New(1, 0, 0),
		})
		if err != nil {
			t.Fatalf("CreateActor(actor%d) failed: %v", i, err)
		}

		if count := sys.ActorCount(); count != i {
			t.Errorf("ActorCount() after creating %d actors = %v, want %d", i, count, i)
		}
	}
}

func TestSystem_MaxActors(t *testing.T) {
	sys, err := NewSystem(SystemConfig{
		Name:            "test-system",
		DefaultProtocol: version.New(1, 0, 0),
		MaxActors:       2,
	})
	if err != nil {
		t.Fatalf("NewSystem() failed: %v", err)
	}

	// Create first actor
	_, err = sys.CreateActor(Config{ID: "actor1", Version: version.New(1, 0, 0)})
	if err != nil {
		t.Fatalf("CreateActor(actor1) failed: %v", err)
	}

	// Create second actor
	_, err = sys.CreateActor(Config{ID: "actor2", Version: version.New(1, 0, 0)})
	if err != nil {
		t.Fatalf("CreateActor(actor2) failed: %v", err)
	}

	// Try to create third actor (should fail)
	_, err = sys.CreateActor(Config{ID: "actor3", Version: version.New(1, 0, 0)})
	if err == nil {
		t.Error("CreateActor(actor3) should fail when max actors limit reached")
	}
}

func TestSystem_Shutdown(t *testing.T) {
	sys, err := NewSystem(SystemConfig{
		Name:            "test-system",
		DefaultProtocol: version.New(1, 0, 0),
	})
	if err != nil {
		t.Fatalf("NewSystem() failed: %v", err)
	}

	// Create actors
	actor1, err := sys.CreateActor(Config{ID: "actor1", Version: version.New(1, 0, 0)})
	if err != nil {
		t.Fatalf("CreateActor() failed: %v", err)
	}

	_, err = sys.CreateActor(Config{ID: "actor2", Version: version.New(1, 0, 0)})
	if err != nil {
		t.Fatalf("CreateActor() failed: %v", err)
	}

	// Shutdown system
	err = sys.Shutdown()
	if err != nil {
		t.Errorf("Shutdown() error = %v, want nil", err)
	}

	// Verify all actors are shutdown
	if sys.ActorCount() != 0 {
		t.Errorf("Actor count after shutdown = %v, want 0", sys.ActorCount())
	}

	// Verify system context is cancelled
	select {
	case <-sys.Context().Done():
		// Expected
	default:
		t.Error("System context should be cancelled after shutdown")
	}

	// Verify actor context is cancelled
	select {
	case <-actor1.Context().Done():
		// Expected
	default:
		t.Error("Actor context should be cancelled after shutdown")
	}
}

func TestSystem_String(t *testing.T) {
	sys, err := NewSystem(SystemConfig{
		Name:            "test-system",
		DefaultProtocol: version.New(1, 0, 0),
	})
	if err != nil {
		t.Fatalf("NewSystem() failed: %v", err)
	}

	str := sys.String()
	if str == "" {
		t.Error("String() returned empty string")
	}
	if len(str) < len("test-system") {
		t.Errorf("String() = %v, seems too short", str)
	}
}

func TestSystem_Config(t *testing.T) {
	config := SystemConfig{
		Name:            "test-system",
		DefaultProtocol: version.New(1, 2, 3),
		MaxActors:       100,
	}

	sys, err := NewSystem(config)
	if err != nil {
		t.Fatalf("NewSystem() failed: %v", err)
	}

	got := sys.Config()
	if got.Name != config.Name {
		t.Errorf("Config().Name = %v, want %v", got.Name, config.Name)
	}
	if !got.DefaultProtocol.Equals(config.DefaultProtocol) {
		t.Errorf("Config().DefaultProtocol = %v, want %v", got.DefaultProtocol, config.DefaultProtocol)
	}
	if got.MaxActors != config.MaxActors {
		t.Errorf("Config().MaxActors = %v, want %v", got.MaxActors, config.MaxActors)
	}
}
