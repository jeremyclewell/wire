package protocol

import (
	"testing"

	"github.com/user/wire/version"
)

// TestProtocolCompatibleWith verifyeth protocol compatibility checking.
func TestProtocolCompatibleWith(t *testing.T) {
	tests := []struct {
		name       string
		proto1     Protocol
		proto2     Protocol
		compatible bool
	}{
		{
			name: "same protocol and version",
			proto1: Protocol{
				Version: version.Version{1, 0, 0},
				Name:    "wire-text",
			},
			proto2: Protocol{
				Version: version.Version{1, 0, 0},
				Name:    "wire-text",
			},
			compatible: true,
		},
		{
			name: "same protocol, compatible versions",
			proto1: Protocol{
				Version: version.Version{1, 2, 3},
				Name:    "wire-text",
			},
			proto2: Protocol{
				Version: version.Version{1, 5, 0},
				Name:    "wire-text",
			},
			compatible: true,
		},
		{
			name: "same protocol, incompatible MAJOR versions",
			proto1: Protocol{
				Version: version.Version{1, 0, 0},
				Name:    "wire-text",
			},
			proto2: Protocol{
				Version: version.Version{2, 0, 0},
				Name:    "wire-text",
			},
			compatible: false,
		},
		{
			name: "different protocol names",
			proto1: Protocol{
				Version: version.Version{1, 0, 0},
				Name:    "wire-text",
			},
			proto2: Protocol{
				Version: version.Version{1, 0, 0},
				Name:    "wire-json",
			},
			compatible: false,
		},
		{
			name: "different protocols and versions",
			proto1: Protocol{
				Version: version.Version{1, 0, 0},
				Name:    "wire-text",
			},
			proto2: Protocol{
				Version: version.Version{2, 0, 0},
				Name:    "wire-json",
			},
			compatible: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := tt.proto1.CompatibleWith(tt.proto2)
			if result != tt.compatible {
				t.Errorf("Protocol{%s,%v}.CompatibleWith(Protocol{%s,%v}) = %v, want %v",
					tt.proto1.Name, tt.proto1.Version,
					tt.proto2.Name, tt.proto2.Version,
					result, tt.compatible)
			}

			// Test symmetry
			resultReverse := tt.proto2.CompatibleWith(tt.proto1)
			if resultReverse != tt.compatible {
				t.Errorf("CompatibleWith is not symmetric: %v vs %v", result, resultReverse)
			}
		})
	}
}

// TestProtocolStructure verifyeth protocol structure and fields.
func TestProtocolStructure(t *testing.T) {
	proto := Protocol{
		Version: version.Version{1, 2, 3},
		Name:    "wire-text",
		FormatRules: "Text-based messages with UTF-8 encoding",
		Capabilities: []string{"compression", "encryption"},
	}

	if proto.Version.String() != "1.2.3" {
		t.Errorf("Version = %v, want 1.2.3", proto.Version)
	}

	if proto.Name != "wire-text" {
		t.Errorf("Name = %q, want %q", proto.Name, "wire-text")
	}

	if proto.FormatRules == "" {
		t.Error("FormatRules should be set")
	}

	if len(proto.Capabilities) != 2 {
		t.Errorf("Capabilities count = %d, want 2", len(proto.Capabilities))
	}
}
