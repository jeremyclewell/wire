package protocol

import (
	"testing"

	"github.com/user/wire/version"
)

func TestNew(t *testing.T) {
	v := version.New(1, 0, 0)
	p := New("wire-text", v)

	if p.Name != "wire-text" {
		t.Errorf("Name = %q, want %q", p.Name, "wire-text")
	}

	if p.Version != v {
		t.Errorf("Version = %v, want %v", p.Version, v)
	}

	if p.FormatRules == nil {
		t.Error("FormatRules should be initialized")
	}

	if p.Capabilities == nil {
		t.Error("Capabilities should be initialized")
	}
}

func TestCompatibleWith(t *testing.T) {
	v1 := version.New(1, 0, 0)
	v1_5 := version.New(1, 5, 0)
	v2 := version.New(2, 0, 0)

	tests := []struct {
		name       string
		p1         *Protocol
		p2         *Protocol
		compatible bool
	}{
		{
			name:       "same protocol and version",
			p1:         New("wire-text", v1),
			p2:         New("wire-text", v1),
			compatible: true,
		},
		{
			name:       "same protocol, compatible versions",
			p1:         New("wire-text", v1),
			p2:         New("wire-text", v1_5),
			compatible: true,
		},
		{
			name:       "same protocol, incompatible versions",
			p1:         New("wire-text", v1),
			p2:         New("wire-text", v2),
			compatible: false,
		},
		{
			name:       "different protocols, same version",
			p1:         New("wire-text", v1),
			p2:         New("wire-json", v1),
			compatible: false,
		},
		{
			name:       "different protocols, different versions",
			p1:         New("wire-text", v1),
			p2:         New("wire-json", v2),
			compatible: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := tt.p1.CompatibleWith(tt.p2)
			if got != tt.compatible {
				t.Errorf("CompatibleWith() = %v, want %v", got, tt.compatible)
			}

			// Test symmetry
			gotReverse := tt.p2.CompatibleWith(tt.p1)
			if gotReverse != tt.compatible {
				t.Errorf("CompatibleWith() reverse = %v, want %v", gotReverse, tt.compatible)
			}
		})
	}
}

func TestCapabilities(t *testing.T) {
	v := version.New(1, 0, 0)
	p := New("wire-text", v)

	t.Run("AddCapability", func(t *testing.T) {
		p.AddCapability("compression")
		p.AddCapability("encryption")

		if len(p.Capabilities) != 2 {
			t.Errorf("len(Capabilities) = %d, want 2", len(p.Capabilities))
		}
	})

	t.Run("HasCapability returns true for existing", func(t *testing.T) {
		if !p.HasCapability("compression") {
			t.Error("should have compression capability")
		}
		if !p.HasCapability("encryption") {
			t.Error("should have encryption capability")
		}
	})

	t.Run("HasCapability returns false for non-existent", func(t *testing.T) {
		if p.HasCapability("nonexistent") {
			t.Error("should not have nonexistent capability")
		}
	})
}

func TestFormatRules(t *testing.T) {
	v := version.New(1, 0, 0)
	p := New("wire-text", v)

	t.Run("SetFormatRule", func(t *testing.T) {
		p.SetFormatRule("encoding", "utf-8")
		p.SetFormatRule("max-size", "1MB")

		if len(p.FormatRules) != 2 {
			t.Errorf("len(FormatRules) = %d, want 2", len(p.FormatRules))
		}
	})

	t.Run("GetFormatRule returns existing rule", func(t *testing.T) {
		value, exists := p.GetFormatRule("encoding")
		if !exists {
			t.Error("encoding rule should exist")
		}
		if value != "utf-8" {
			t.Errorf("value = %q, want %q", value, "utf-8")
		}
	})

	t.Run("GetFormatRule returns false for non-existent", func(t *testing.T) {
		_, exists := p.GetFormatRule("nonexistent")
		if exists {
			t.Error("nonexistent rule should not exist")
		}
	})
}
