package protocol

import (
	"testing"

	"github.com/user/wire/version"
)

func TestNewProtocol(t *testing.T) {
	name := "test-protocol"
	ver := version.NewVersion(1, 0, 0)

	p := NewProtocol(name, ver)

	if p.Name != name {
		t.Errorf("expected name %v, got %v", name, p.Name)
	}

	if p.Version != ver {
		t.Errorf("expected version %v, got %v", ver, p.Version)
	}

	if p.FormatRules == nil {
		t.Error("FormatRules should be initialized")
	}

	if p.Capabilities == nil {
		t.Error("Capabilities should be initialized")
	}
}

func TestProtocolCompatibleWith(t *testing.T) {
	tests := []struct {
		name     string
		p1       Protocol
		p2       Protocol
		expected bool
	}{
		{
			name:     "same protocol and version",
			p1:       NewProtocol("test", version.NewVersion(1, 0, 0)),
			p2:       NewProtocol("test", version.NewVersion(1, 0, 0)),
			expected: true,
		},
		{
			name:     "same protocol, compatible versions",
			p1:       NewProtocol("test", version.NewVersion(1, 0, 0)),
			p2:       NewProtocol("test", version.NewVersion(1, 1, 0)),
			expected: true,
		},
		{
			name:     "same protocol, incompatible major version",
			p1:       NewProtocol("test", version.NewVersion(1, 0, 0)),
			p2:       NewProtocol("test", version.NewVersion(2, 0, 0)),
			expected: false,
		},
		{
			name:     "different protocol names",
			p1:       NewProtocol("protocol-a", version.NewVersion(1, 0, 0)),
			p2:       NewProtocol("protocol-b", version.NewVersion(1, 0, 0)),
			expected: false,
		},
		{
			name:     "different protocol names, same version",
			p1:       NewProtocol("json", version.NewVersion(1, 0, 0)),
			p2:       NewProtocol("xml", version.NewVersion(1, 0, 0)),
			expected: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := tt.p1.CompatibleWith(tt.p2)
			if got != tt.expected {
				t.Errorf("Protocol.CompatibleWith() = %v, want %v for %v and %v",
					got, tt.expected, tt.p1.Name, tt.p2.Name)
			}
		})
	}
}

func TestProtocolCapabilities(t *testing.T) {
	p := NewProtocol("test", version.NewVersion(1, 0, 0))

	// Add capabilities
	p.Capabilities = append(p.Capabilities, "compression")
	p.Capabilities = append(p.Capabilities, "encryption")

	if len(p.Capabilities) != 2 {
		t.Errorf("expected 2 capabilities, got %d", len(p.Capabilities))
	}

	if p.Capabilities[0] != "compression" {
		t.Errorf("expected first capability to be 'compression', got %v", p.Capabilities[0])
	}

	if p.Capabilities[1] != "encryption" {
		t.Errorf("expected second capability to be 'encryption', got %v", p.Capabilities[1])
	}
}

func TestProtocolFormatRules(t *testing.T) {
	p := NewProtocol("test", version.NewVersion(1, 0, 0))

	// Add format rules
	p.FormatRules["encoding"] = "UTF-8"
	p.FormatRules["max_size"] = "1MB"

	if len(p.FormatRules) != 2 {
		t.Errorf("expected 2 format rules, got %d", len(p.FormatRules))
	}

	if p.FormatRules["encoding"] != "UTF-8" {
		t.Errorf("expected encoding rule to be 'UTF-8', got %v", p.FormatRules["encoding"])
	}

	if p.FormatRules["max_size"] != "1MB" {
		t.Errorf("expected max_size rule to be '1MB', got %v", p.FormatRules["max_size"])
	}
}
