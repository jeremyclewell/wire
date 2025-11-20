package protocol

import (
	"testing"

	"github.com/wire-framework/wire/version"
)

func TestNew(t *testing.T) {
	v := version.New(1, 0, 0)
	p := New("test-protocol", v)

	if p == nil {
		t.Fatal("New() returned nil")
	}
	if p.Name != "test-protocol" {
		t.Errorf("Name = %v, want test-protocol", p.Name)
	}
	if !p.Version.Equals(v) {
		t.Errorf("Version = %v, want %v", p.Version, v)
	}
	if p.FormatRules == nil {
		t.Error("FormatRules should be initialized")
	}
	if p.Capabilities == nil {
		t.Error("Capabilities should be initialized")
	}
}

func TestProtocol_WithFormatRule(t *testing.T) {
	p := New("test", version.New(1, 0, 0))
	p.WithFormatRule("encoding", "utf-8")
	p.WithFormatRule("max-size", "1024")

	if len(p.FormatRules) != 2 {
		t.Errorf("FormatRules count = %v, want 2", len(p.FormatRules))
	}
	if p.FormatRules["encoding"] != "utf-8" {
		t.Errorf("FormatRules[encoding] = %v, want utf-8", p.FormatRules["encoding"])
	}
	if p.FormatRules["max-size"] != "1024" {
		t.Errorf("FormatRules[max-size] = %v, want 1024", p.FormatRules["max-size"])
	}
}

func TestProtocol_WithCapability(t *testing.T) {
	p := New("test", version.New(1, 0, 0))
	p.WithCapability("text-messages")
	p.WithCapability("binary-messages")

	if len(p.Capabilities) != 2 {
		t.Errorf("Capabilities count = %v, want 2", len(p.Capabilities))
	}
	if !p.HasCapability("text-messages") {
		t.Error("Should have text-messages capability")
	}
	if !p.HasCapability("binary-messages") {
		t.Error("Should have binary-messages capability")
	}
}

func TestProtocol_HasCapability(t *testing.T) {
	p := New("test", version.New(1, 0, 0)).
		WithCapability("cap1").
		WithCapability("cap2")

	tests := []struct {
		capability string
		want       bool
	}{
		{"cap1", true},
		{"cap2", true},
		{"cap3", false},
		{"", false},
	}

	for _, tt := range tests {
		t.Run(tt.capability, func(t *testing.T) {
			if got := p.HasCapability(tt.capability); got != tt.want {
				t.Errorf("HasCapability(%v) = %v, want %v", tt.capability, got, tt.want)
			}
		})
	}
}

func TestProtocol_CompatibleWith(t *testing.T) {
	p1_0_0 := New("wire", version.New(1, 0, 0))
	p1_1_0 := New("wire", version.New(1, 1, 0))
	p2_0_0 := New("wire", version.New(2, 0, 0))
	pOther := New("other", version.New(1, 0, 0))

	tests := []struct {
		name  string
		p1    *Protocol
		p2    *Protocol
		want  bool
	}{
		{
			name: "same version",
			p1:   p1_0_0,
			p2:   New("wire", version.New(1, 0, 0)),
			want: true,
		},
		{
			name: "compatible versions",
			p1:   p1_0_0,
			p2:   p1_1_0,
			want: true,
		},
		{
			name: "incompatible major versions",
			p1:   p1_0_0,
			p2:   p2_0_0,
			want: false,
		},
		{
			name: "different protocol names",
			p1:   p1_0_0,
			p2:   pOther,
			want: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.p1.CompatibleWith(tt.p2); got != tt.want {
				t.Errorf("CompatibleWith() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestProtocol_String(t *testing.T) {
	p := New("test-protocol", version.New(1, 2, 3)).
		WithCapability("cap1").
		WithCapability("cap2")

	str := p.String()
	if str == "" {
		t.Error("String() returned empty string")
	}
	if len(str) < len("test-protocol") {
		t.Errorf("String() = %v, seems too short", str)
	}
}

func TestProtocol_Clone(t *testing.T) {
	original := New("test", version.New(1, 0, 0)).
		WithFormatRule("rule1", "value1").
		WithFormatRule("rule2", "value2").
		WithCapability("cap1").
		WithCapability("cap2")

	clone := original.Clone()

	// Verify all fields are copied
	if clone.Name != original.Name {
		t.Errorf("Clone Name = %v, want %v", clone.Name, original.Name)
	}
	if !clone.Version.Equals(original.Version) {
		t.Errorf("Clone Version = %v, want %v", clone.Version, original.Version)
	}
	if len(clone.FormatRules) != len(original.FormatRules) {
		t.Errorf("Clone FormatRules count = %v, want %v", len(clone.FormatRules), len(original.FormatRules))
	}
	if len(clone.Capabilities) != len(original.Capabilities) {
		t.Errorf("Clone Capabilities count = %v, want %v", len(clone.Capabilities), len(original.Capabilities))
	}

	// Verify deep copy of FormatRules
	for k, v := range original.FormatRules {
		if clone.FormatRules[k] != v {
			t.Errorf("Clone FormatRules[%v] = %v, want %v", k, clone.FormatRules[k], v)
		}
	}

	// Verify modifying clone doesn't affect original
	clone.WithFormatRule("rule3", "value3")
	if _, ok := original.FormatRules["rule3"]; ok {
		t.Error("Modifying clone FormatRules should not affect original")
	}

	clone.WithCapability("cap3")
	if original.HasCapability("cap3") {
		t.Error("Modifying clone Capabilities should not affect original")
	}
}

func TestProtocol_ChainedMethods(t *testing.T) {
	p := New("test", version.New(1, 0, 0)).
		WithFormatRule("r1", "v1").
		WithFormatRule("r2", "v2").
		WithCapability("c1").
		WithCapability("c2")

	if len(p.FormatRules) != 2 {
		t.Errorf("FormatRules count = %v, want 2", len(p.FormatRules))
	}
	if len(p.Capabilities) != 2 {
		t.Errorf("Capabilities count = %v, want 2", len(p.Capabilities))
	}
}

func TestDefaultProtocols(t *testing.T) {
	// Test Wire1_0_0
	if Wire1_0_0 == nil {
		t.Fatal("Wire1_0_0 should not be nil")
	}
	if Wire1_0_0.Name != "wire" {
		t.Errorf("Wire1_0_0.Name = %v, want wire", Wire1_0_0.Name)
	}
	if !Wire1_0_0.Version.Equals(version.New(1, 0, 0)) {
		t.Errorf("Wire1_0_0.Version = %v, want 1.0.0", Wire1_0_0.Version)
	}
	if !Wire1_0_0.HasCapability("text-messages") {
		t.Error("Wire1_0_0 should have text-messages capability")
	}

	// Test Wire1_1_0
	if Wire1_1_0 == nil {
		t.Fatal("Wire1_1_0 should not be nil")
	}
	if !Wire1_1_0.Version.Equals(version.New(1, 1, 0)) {
		t.Errorf("Wire1_1_0.Version = %v, want 1.1.0", Wire1_1_0.Version)
	}
	if !Wire1_1_0.HasCapability("message-replay") {
		t.Error("Wire1_1_0 should have message-replay capability")
	}

	// Test compatibility
	if !Wire1_0_0.CompatibleWith(Wire1_1_0) {
		t.Error("Wire1_0_0 should be compatible with Wire1_1_0")
	}
}
