package protocol

import (
	"testing"

	"github.com/user/wire/version"
)

func TestNewProtocol(t *testing.T) {
	v := version.Version{Major: 1, Minor: 0, Build: 0}
	p := NewProtocol("test-protocol", v)

	if p.Name != "test-protocol" {
		t.Errorf("NewProtocol() Name = %v, want test-protocol", p.Name)
	}

	if p.Version != v {
		t.Errorf("NewProtocol() Version = %v, want %v", p.Version, v)
	}

	if p.FormatRules == nil {
		t.Error("NewProtocol() did not initialize FormatRules")
	}

	if p.Capabilities == nil {
		t.Error("NewProtocol() did not initialize Capabilities")
	}
}

func TestProtocolCompatibleWith(t *testing.T) {
	tests := []struct {
		name       string
		p1         *Protocol
		p2         *Protocol
		compatible bool
	}{
		{
			"Same name and version compatible",
			NewProtocol("proto", version.Version{1, 0, 0}),
			NewProtocol("proto", version.Version{1, 5, 0}),
			true,
		},
		{
			"Different name incompatible",
			NewProtocol("proto1", version.Version{1, 0, 0}),
			NewProtocol("proto2", version.Version{1, 0, 0}),
			false,
		},
		{
			"Different major version incompatible",
			NewProtocol("proto", version.Version{1, 0, 0}),
			NewProtocol("proto", version.Version{2, 0, 0}),
			false,
		},
		{
			"Same major different minor compatible",
			NewProtocol("proto", version.Version{1, 2, 0}),
			NewProtocol("proto", version.Version{1, 3, 0}),
			true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.p1.CompatibleWith(tt.p2); got != tt.compatible {
				t.Errorf("Protocol.CompatibleWith() = %v, want %v", got, tt.compatible)
			}
		})
	}
}

func TestProtocolCapabilities(t *testing.T) {
	v := version.Version{Major: 1, Minor: 0, Build: 0}
	p := NewProtocol("test", v)

	// Initially no capabilities
	if p.HasCapability("streaming") {
		t.Error("HasCapability() returned true for non-existent capability")
	}

	// Add capability
	p.AddCapability("streaming")
	if !p.HasCapability("streaming") {
		t.Error("HasCapability() returned false after adding capability")
	}

	// Add duplicate (should not duplicate)
	p.AddCapability("streaming")
	count := 0
	for _, c := range p.Capabilities {
		if c == "streaming" {
			count++
		}
	}
	if count != 1 {
		t.Errorf("AddCapability() duplicated capability, found %d instances", count)
	}
}
