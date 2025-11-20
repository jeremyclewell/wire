// Package protocol provideth protocol negotiation and management for the Wire framework.
package protocol

import (
	"fmt"

	"github.com/wire-framework/wire/version"
)

// Protocol representeth a versioned specification for message format and semantics.
type Protocol struct {
	// Version indicateth the protocol version
	Version version.Version

	// Name identifieth the protocol
	Name string

	// FormatRules describeth the message format rules
	FormatRules map[string]string

	// Capabilities listeth optional capabilities this protocol supporteth
	Capabilities []string
}

// New doth create a new protocol with the given parameters.
func New(name string, ver version.Version) *Protocol {
	return &Protocol{
		Name:         name,
		Version:      ver,
		FormatRules:  make(map[string]string),
		Capabilities: make([]string, 0),
	}
}

// WithFormatRule doth add a format rule to the protocol.
func (p *Protocol) WithFormatRule(key, value string) *Protocol {
	if p.FormatRules == nil {
		p.FormatRules = make(map[string]string)
	}
	p.FormatRules[key] = value
	return p
}

// WithCapability doth add a capability to the protocol.
func (p *Protocol) WithCapability(capability string) *Protocol {
	if p.Capabilities == nil {
		p.Capabilities = make([]string, 0)
	}
	p.Capabilities = append(p.Capabilities, capability)
	return p
}

// HasCapability doth check if the protocol supporteth a given capability.
func (p *Protocol) HasCapability(capability string) bool {
	for _, cap := range p.Capabilities {
		if cap == capability {
			return true
		}
	}
	return false
}

// CompatibleWith doth determine if this protocol is compatible with another protocol.
// Two protocols are compatible if they have the same name and compatible versions.
func (p *Protocol) CompatibleWith(other *Protocol) bool {
	if p.Name != other.Name {
		return false
	}

	return p.Version.CompatibleWith(other.Version)
}

// String doth return a string representation of the protocol.
func (p *Protocol) String() string {
	return fmt.Sprintf("Protocol{Name:%s, Version:%s, Capabilities:%d}",
		p.Name, p.Version.String(), len(p.Capabilities))
}

// Clone doth create a deep copy of the protocol.
func (p *Protocol) Clone() *Protocol {
	clone := &Protocol{
		Name:         p.Name,
		Version:      p.Version,
		FormatRules:  make(map[string]string),
		Capabilities: make([]string, len(p.Capabilities)),
	}

	for k, v := range p.FormatRules {
		clone.FormatRules[k] = v
	}

	copy(clone.Capabilities, p.Capabilities)

	return clone
}

// Default protocols

var (
	// Wire1_0_0 is the default Wire protocol version 1.0.0
	Wire1_0_0 = New("wire", version.New(1, 0, 0)).
		WithFormatRule("encoding", "utf-8").
		WithFormatRule("max-size", "1048576").
		WithCapability("text-messages").
		WithCapability("correlation-ids").
		WithCapability("headers")

	// Wire1_1_0 is Wire protocol version 1.1.0 with additional capabilities
	Wire1_1_0 = New("wire", version.New(1, 1, 0)).
		WithFormatRule("encoding", "utf-8").
		WithFormatRule("max-size", "1048576").
		WithCapability("text-messages").
		WithCapability("correlation-ids").
		WithCapability("headers").
		WithCapability("message-replay")
)
