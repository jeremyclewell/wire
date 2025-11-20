package actor

import (
	"testing"

	"github.com/wire-framework/wire/version"
)

func TestState_String(t *testing.T) {
	tests := []struct {
		state State
		want  string
	}{
		{Created, "Created"},
		{Active, "Active"},
		{Paused, "Paused"},
		{Shutdown, "Shutdown"},
	}

	for _, tt := range tests {
		t.Run(tt.want, func(t *testing.T) {
			if got := tt.state.String(); got != tt.want {
				t.Errorf("State.String() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestNew(t *testing.T) {
	v := version.New(1, 0, 0)

	tests := []struct {
		name    string
		cfg     Config
		wantErr bool
	}{
		{
			name: "valid config",
			cfg: Config{
				ID:                 "actor1",
				MailboxSize:        50,
				SupportedProtocols: []version.Version{v},
				Version:            v,
			},
			wantErr: false,
		},
		{
			name: "empty ID",
			cfg: Config{
				ID:          "",
				MailboxSize: 50,
			},
			wantErr: true,
		},
		{
			name: "default mailbox size",
			cfg: Config{
				ID:          "actor1",
				MailboxSize: 0,
				Version:     v,
			},
			wantErr: false,
		},
		{
			name: "default protocols",
			cfg: Config{
				ID:      "actor1",
				Version: v,
			},
			wantErr: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			actor, err := New(tt.cfg)
			if (err != nil) != tt.wantErr {
				t.Errorf("New() error = %v, wantErr %v", err, tt.wantErr)
				return
			}

			if !tt.wantErr {
				if actor == nil {
					t.Fatal("New() returned nil actor without error")
				}
				if actor.ID != tt.cfg.ID {
					t.Errorf("ID = %v, want %v", actor.ID, tt.cfg.ID)
				}
				if actor.State() != Created {
					t.Errorf("State = %v, want Created", actor.State())
				}
				if actor.Mailbox == nil {
					t.Error("Mailbox should be initialized")
				}
				if actor.Metadata == nil {
					t.Error("Metadata should be initialized")
				}
				if len(actor.SupportedProtocols) == 0 {
					t.Error("SupportedProtocols should have at least one default")
				}
				if actor.CreatedAt.IsZero() {
					t.Error("CreatedAt should be set")
				}
				if actor.Context() == nil {
					t.Error("Context should be initialized")
				}
			}
		})
	}
}

func TestActor_State(t *testing.T) {
	actor, err := New(Config{
		ID:      "actor1",
		Version: version.New(1, 0, 0),
	})
	if err != nil {
		t.Fatalf("New() failed: %v", err)
	}

	// Initial state should be Created
	if actor.State() != Created {
		t.Errorf("Initial state = %v, want Created", actor.State())
	}

	// Test state transition
	actor.setState(Active)
	if actor.State() != Active {
		t.Errorf("State after transition = %v, want Active", actor.State())
	}

	actor.setState(Paused)
	if actor.State() != Paused {
		t.Errorf("State after transition = %v, want Paused", actor.State())
	}

	actor.setState(Shutdown)
	if actor.State() != Shutdown {
		t.Errorf("State after transition = %v, want Shutdown", actor.State())
	}
}

func TestActor_SupportsProtocol(t *testing.T) {
	v1 := version.New(1, 0, 0)
	v1_1 := version.New(1, 1, 0)
	v2 := version.New(2, 0, 0)

	actor, err := New(Config{
		ID:                 "actor1",
		SupportedProtocols: []version.Version{v1, v1_1},
		Version:            v1,
	})
	if err != nil {
		t.Fatalf("New() failed: %v", err)
	}

	tests := []struct {
		name     string
		protocol version.Version
		want     bool
	}{
		{
			name:     "exact match v1.0.0",
			protocol: v1,
			want:     true,
		},
		{
			name:     "exact match v1.1.0",
			protocol: v1_1,
			want:     true,
		},
		{
			name:     "compatible v1.2.0",
			protocol: version.New(1, 2, 0),
			want:     true,
		},
		{
			name:     "incompatible v2.0.0",
			protocol: v2,
			want:     false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := actor.SupportsProtocol(tt.protocol); got != tt.want {
				t.Errorf("SupportsProtocol() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestActor_Metadata(t *testing.T) {
	actor, err := New(Config{
		ID:      "actor1",
		Version: version.New(1, 0, 0),
		Metadata: map[string]string{
			"initial": "value",
		},
	})
	if err != nil {
		t.Fatalf("New() failed: %v", err)
	}

	// Test getting existing metadata
	if val, ok := actor.GetMetadata("initial"); !ok || val != "value" {
		t.Errorf("GetMetadata(initial) = %v, %v, want value, true", val, ok)
	}

	// Test getting non-existent metadata
	if _, ok := actor.GetMetadata("nonexistent"); ok {
		t.Error("GetMetadata(nonexistent) should return false")
	}

	// Test setting metadata
	actor.SetMetadata("new", "newvalue")
	if val, ok := actor.GetMetadata("new"); !ok || val != "newvalue" {
		t.Errorf("GetMetadata(new) = %v, %v, want newvalue, true", val, ok)
	}

	// Test overwriting metadata
	actor.SetMetadata("initial", "updated")
	if val, ok := actor.GetMetadata("initial"); !ok || val != "updated" {
		t.Errorf("GetMetadata(initial) = %v, %v, want updated, true", val, ok)
	}
}

func TestActor_String(t *testing.T) {
	v := version.New(1, 2, 3)
	actor, err := New(Config{
		ID:      "test-actor",
		Version: v,
	})
	if err != nil {
		t.Fatalf("New() failed: %v", err)
	}

	str := actor.String()
	// String should contain ID, State, and Version
	if str == "" {
		t.Error("String() returned empty string")
	}
	// Basic check that it contains the actor ID
	if len(str) < len("test-actor") {
		t.Errorf("String() = %v, seems too short", str)
	}
}

func TestActor_Context(t *testing.T) {
	actor, err := New(Config{
		ID:      "actor1",
		Version: version.New(1, 0, 0),
	})
	if err != nil {
		t.Fatalf("New() failed: %v", err)
	}

	ctx := actor.Context()
	if ctx == nil {
		t.Fatal("Context() returned nil")
	}

	// Context should not be cancelled initially
	select {
	case <-ctx.Done():
		t.Error("Context should not be cancelled initially")
	default:
		// Expected
	}

	// Cancel the context
	actor.cancel()

	// Context should now be cancelled
	select {
	case <-ctx.Done():
		// Expected
	default:
		t.Error("Context should be cancelled after calling cancel()")
	}
}
