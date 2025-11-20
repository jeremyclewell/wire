package protocol

import (
	"testing"

	"github.com/jeremyclewellclewell/wire/version"
)

func TestNewProtocol(t *testing.T) {
	v := version.New(1, 0, 0)
	p := New(v, "test-protocol")

	if p == nil {
		t.Fatal("New() returned nil")
	}

	if p.Version != v {
		t.Errorf("New() Version = %v, expected %v", p.Version, v)
	}

	if p.Name != "test-protocol" {
		t.Errorf("New() Name = %q, expected %q", p.Name, "test-protocol")
	}

	if p.FormatRules == nil {
		t.Error("New() created protocol with nil FormatRules")
	}

	if p.Capabilities == nil {
		t.Error("New() created protocol with nil Capabilities")
	}
}

func TestProtocolWithFormatRule(t *testing.T) {
	v := version.New(1, 0, 0)
	p := New(v, "test-protocol")

	p.WithFormatRule("encoding", "utf-8").WithFormatRule("max-size", "1MB")

	if val, exists := p.FormatRules["encoding"]; !exists || val != "utf-8" {
		t.Errorf("FormatRules[encoding] = %q, expected %q", val, "utf-8")
	}

	if val, exists := p.FormatRules["max-size"]; !exists || val != "1MB" {
		t.Errorf("FormatRules[max-size] = %q, expected %q", val, "1MB")
	}
}

func TestProtocolWithCapability(t *testing.T) {
	v := version.New(1, 0, 0)
	p := New(v, "test-protocol")

	p.WithCapability("streaming").WithCapability("compression")

	if len(p.Capabilities) != 2 {
		t.Errorf("Capabilities length = %d, expected 2", len(p.Capabilities))
	}

	if !p.HasCapability("streaming") {
		t.Error("Protocol should have 'streaming' capability")
	}

	if !p.HasCapability("compression") {
		t.Error("Protocol should have 'compression' capability")
	}

	if p.HasCapability("nonexistent") {
		t.Error("Protocol should not have 'nonexistent' capability")
	}
}

func TestProtocolCompatibleWith(t *testing.T) {
	tests := []struct {
		name       string
		version1   version.Version
		version2   version.Version
		compatible bool
	}{
		{
			name:       "exact match",
			version1:   version.New(1, 0, 0),
			version2:   version.New(1, 0, 0),
			compatible: true,
		},
		{
			name:       "compatible minor version",
			version1:   version.New(1, 2, 0),
			version2:   version.New(1, 0, 0),
			compatible: true,
		},
		{
			name:       "incompatible major version",
			version1:   version.New(2, 0, 0),
			version2:   version.New(1, 0, 0),
			compatible: false,
		},
		{
			name:       "compatible build version",
			version1:   version.New(1, 0, 5),
			version2:   version.New(1, 0, 0),
			compatible: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			p1 := New(tt.version1, "protocol1")
			p2 := New(tt.version2, "protocol2")

			result := p1.CompatibleWith(p2)
			if result != tt.compatible {
				t.Errorf("Protocol(%s).CompatibleWith(%s) = %v, expected %v",
					tt.version1.String(), tt.version2.String(), result, tt.compatible)
			}
		})
	}
}

func TestProtocolGetFormatRule(t *testing.T) {
	v := version.New(1, 0, 0)
	p := New(v, "test-protocol")

	p.WithFormatRule("encoding", "utf-8")

	val, exists := p.GetFormatRule("encoding")
	if !exists {
		t.Error("GetFormatRule() returned exists=false for existing rule")
	}
	if val != "utf-8" {
		t.Errorf("GetFormatRule() = %q, expected %q", val, "utf-8")
	}

	_, exists = p.GetFormatRule("nonexistent")
	if exists {
		t.Error("GetFormatRule() returned exists=true for non-existent rule")
	}
}

func TestProtocolHasCapability(t *testing.T) {
	v := version.New(1, 0, 0)
	p := New(v, "test-protocol")

	p.WithCapability("streaming")

	if !p.HasCapability("streaming") {
		t.Error("HasCapability() returned false for existing capability")
	}

	if p.HasCapability("nonexistent") {
		t.Error("HasCapability() returned true for non-existent capability")
	}
}
