package protocol

import (
	"testing"

	"github.com/user/wire/version"
)

func TestNewProtocol(t *testing.T) {
	name := "wire-protocol"
	ver := version.Version{Major: 1, Minor: 0, Build: 0}

	proto := NewProtocol(name, ver)

	if proto.Name != name {
		t.Errorf("Protocol.Name = %v, want %v", proto.Name, name)
	}

	if proto.Version != ver {
		t.Errorf("Protocol.Version = %v, want %v", proto.Version, ver)
	}

	if proto.FormatRules == nil {
		t.Error("Protocol.FormatRules should not be nil")
	}

	if proto.Capabilities == nil {
		t.Error("Protocol.Capabilities should not be nil")
	}
}

func TestProtocolCompatibleWith(t *testing.T) {
	tests := []struct {
		name       string
		p1         Protocol
		p2         Protocol
		compatible bool
	}{
		{
			name:       "same protocol same version",
			p1:         NewProtocol("wire", version.Version{Major: 1, Minor: 0, Build: 0}),
			p2:         NewProtocol("wire", version.Version{Major: 1, Minor: 0, Build: 0}),
			compatible: true,
		},
		{
			name:       "same protocol compatible versions",
			p1:         NewProtocol("wire", version.Version{Major: 1, Minor: 0, Build: 0}),
			p2:         NewProtocol("wire", version.Version{Major: 1, Minor: 5, Build: 10}),
			compatible: true,
		},
		{
			name:       "same protocol incompatible versions",
			p1:         NewProtocol("wire", version.Version{Major: 1, Minor: 0, Build: 0}),
			p2:         NewProtocol("wire", version.Version{Major: 2, Minor: 0, Build: 0}),
			compatible: false,
		},
		{
			name:       "different protocols same version",
			p1:         NewProtocol("wire", version.Version{Major: 1, Minor: 0, Build: 0}),
			p2:         NewProtocol("other", version.Version{Major: 1, Minor: 0, Build: 0}),
			compatible: false,
		},
		{
			name:       "different protocols different versions",
			p1:         NewProtocol("wire", version.Version{Major: 1, Minor: 0, Build: 0}),
			p2:         NewProtocol("other", version.Version{Major: 2, Minor: 0, Build: 0}),
			compatible: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := tt.p1.CompatibleWith(tt.p2)
			if result != tt.compatible {
				t.Errorf("Protocol.CompatibleWith() = %v, want %v", result, tt.compatible)
			}
		})
	}
}

func TestProtocolCapabilities(t *testing.T) {
	proto := NewProtocol("wire", version.Version{Major: 1, Minor: 0, Build: 0})
	proto.Capabilities = []string{"streaming", "compression"}

	if len(proto.Capabilities) != 2 {
		t.Errorf("len(Capabilities) = %v, want 2", len(proto.Capabilities))
	}

	if proto.Capabilities[0] != "streaming" {
		t.Errorf("Capabilities[0] = %v, want streaming", proto.Capabilities[0])
	}
}

func TestProtocolFormatRules(t *testing.T) {
	proto := NewProtocol("wire", version.Version{Major: 1, Minor: 0, Build: 0})
	proto.FormatRules["encoding"] = "utf-8"
	proto.FormatRules["max_size"] = "1048576"

	if proto.FormatRules["encoding"] != "utf-8" {
		t.Errorf("FormatRules[encoding] = %v, want utf-8", proto.FormatRules["encoding"])
	}

	if proto.FormatRules["max_size"] != "1048576" {
		t.Errorf("FormatRules[max_size] = %v, want 1048576", proto.FormatRules["max_size"])
	}
}
