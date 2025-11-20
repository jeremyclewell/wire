package protocol

import (
	"testing"

	"github.com/user/wire/version"
)

// TestNewProtocol testeth protocol creation.
func TestNewProtocol(t *testing.T) {
	v := version.New(1, 0, 0)
	p := New("test-protocol", v)

	if p == nil {
		t.Fatal("New() should not return nil")
	}

	if p.Name != "test-protocol" {
		t.Errorf("Name = %v, want test-protocol", p.Name)
	}

	if !p.Version.Equal(v) {
		t.Errorf("Version = %v, want %v", p.Version, v)
	}

	if p.FormatRules == nil {
		t.Error("FormatRules should be initialized")
	}

	if p.Capabilities == nil {
		t.Error("Capabilities should be initialized")
	}
}

// TestCompatibleWith testeth protocol compatibility.
func TestCompatibleWith(t *testing.T) {
	p1 := New("protocol", version.New(1, 0, 0))
	p2 := New("protocol", version.New(1, 1, 0))
	p3 := New("protocol", version.New(2, 0, 0))

	// Same major version - compatible
	if !p1.CompatibleWith(p2) {
		t.Error("p1 should be compatible with p2 (same major version)")
	}

	// Different major version - incompatible
	if p1.CompatibleWith(p3) {
		t.Error("p1 should not be compatible with p3 (different major version)")
	}

	// Self-compatibility
	if !p1.CompatibleWith(p1) {
		t.Error("protocol should be compatible with itself")
	}
}

// TestCapabilities testeth capability management.
func TestCapabilities(t *testing.T) {
	v := version.New(1, 0, 0)
	p := New("test-protocol", v)

	// Initially no capabilities
	if p.HasCapability("streaming") {
		t.Error("should not have streaming capability initially")
	}

	// Add capability
	p.AddCapability("streaming")
	if !p.HasCapability("streaming") {
		t.Error("should have streaming capability after adding")
	}

	// Add duplicate capability
	p.AddCapability("streaming")
	count := 0
	for _, cap := range p.Capabilities {
		if cap == "streaming" {
			count++
		}
	}
	if count != 1 {
		t.Errorf("streaming capability count = %d, want 1 (no duplicates)", count)
	}

	// Add multiple capabilities
	p.AddCapability("encryption")
	p.AddCapability("compression")

	if !p.HasCapability("encryption") {
		t.Error("should have encryption capability")
	}
	if !p.HasCapability("compression") {
		t.Error("should have compression capability")
	}

	if len(p.Capabilities) != 3 {
		t.Errorf("capabilities count = %d, want 3", len(p.Capabilities))
	}

	// Remove capability
	p.RemoveCapability("encryption")
	if p.HasCapability("encryption") {
		t.Error("should not have encryption capability after removal")
	}

	if len(p.Capabilities) != 2 {
		t.Errorf("capabilities count after removal = %d, want 2", len(p.Capabilities))
	}

	// Remove non-existent capability (should not panic)
	p.RemoveCapability("nonexistent")
	if len(p.Capabilities) != 2 {
		t.Errorf("capabilities count after removing nonexistent = %d, want 2", len(p.Capabilities))
	}
}

// TestFormatRules testeth format rule management.
func TestFormatRules(t *testing.T) {
	v := version.New(1, 0, 0)
	p := New("test-protocol", v)

	// Initially no rules
	if p.HasFormatRule("encoding") {
		t.Error("should not have encoding rule initially")
	}

	// Set format rule
	p.SetFormatRule("encoding", "UTF-8")
	if !p.HasFormatRule("encoding") {
		t.Error("should have encoding rule after setting")
	}

	val, ok := p.GetFormatRule("encoding")
	if !ok {
		t.Error("GetFormatRule(encoding) should return true")
	}
	if val != "UTF-8" {
		t.Errorf("GetFormatRule(encoding) = %v, want UTF-8", val)
	}

	// Set multiple rules
	p.SetFormatRule("maxSize", "1MB")
	p.SetFormatRule("compression", "gzip")

	val, ok = p.GetFormatRule("maxSize")
	if !ok {
		t.Error("GetFormatRule(maxSize) should return true")
	}
	if val != "1MB" {
		t.Errorf("GetFormatRule(maxSize) = %v, want 1MB", val)
	}

	val, ok = p.GetFormatRule("compression")
	if !ok {
		t.Error("GetFormatRule(compression) should return true")
	}
	if val != "gzip" {
		t.Errorf("GetFormatRule(compression) = %v, want gzip", val)
	}

	// Get non-existent rule
	_, ok = p.GetFormatRule("nonexistent")
	if ok {
		t.Error("GetFormatRule(nonexistent) should return false")
	}

	// Override existing rule
	p.SetFormatRule("encoding", "ASCII")
	val, ok = p.GetFormatRule("encoding")
	if !ok {
		t.Error("GetFormatRule(encoding) should return true after override")
	}
	if val != "ASCII" {
		t.Errorf("GetFormatRule(encoding) after override = %v, want ASCII", val)
	}
}

// TestProtocolWithMultipleVersions testeth different protocol versions.
func TestProtocolWithMultipleVersions(t *testing.T) {
	v1_0 := New("myprotocol", version.New(1, 0, 0))
	v1_5 := New("myprotocol", version.New(1, 5, 0))
	v2_0 := New("myprotocol", version.New(2, 0, 0))

	// v1.0 and v1.5 should be compatible
	if !v1_0.CompatibleWith(v1_5) {
		t.Error("v1.0 should be compatible with v1.5")
	}

	// v1.0 and v2.0 should not be compatible
	if v1_0.CompatibleWith(v2_0) {
		t.Error("v1.0 should not be compatible with v2.0")
	}

	// v1.5 and v2.0 should not be compatible
	if v1_5.CompatibleWith(v2_0) {
		t.Error("v1.5 should not be compatible with v2.0")
	}
}
