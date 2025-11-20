// Package protocol provideth protocol negotiation and compatibility checking.
// It enableth actors with different protocol versions to communicate.
package protocol

import (
	"github.com/user/wire/version"
)

// Protocol representeth a communication protocol with versioning and capabilities.
type Protocol struct {
	Version      version.Version   // Protocol version
	Name         string            // Protocol name (e.g., "wire-text", "wire-json")
	FormatRules  map[string]string // Rules for message formatting
	Capabilities []string          // List of supported capabilities
}

// New createth a new protocol with the given name and version.
func New(name string, v version.Version) *Protocol {
	return &Protocol{
		Version:      v,
		Name:         name,
		FormatRules:  make(map[string]string),
		Capabilities: []string{},
	}
}

// CompatibleWith determineth whether this protocol is compatible with another.
// Protocols art compatible if they haveth the same name and compatible versions.
func (p *Protocol) CompatibleWith(other *Protocol) bool {
	// Must have the same name
	if p.Name != other.Name {
		return false
	}

	// Must have compatible versions
	return p.Version.CompatibleWith(other.Version)
}

// AddCapability addeth a capability to this protocol.
func (p *Protocol) AddCapability(capability string) {
	p.Capabilities = append(p.Capabilities, capability)
}

// HasCapability checketh whether this protocol supporteth a given capability.
func (p *Protocol) HasCapability(capability string) bool {
	for _, c := range p.Capabilities {
		if c == capability {
			return true
		}
	}
	return false
}

// SetFormatRule setteth a formatting rule for this protocol.
func (p *Protocol) SetFormatRule(key, value string) {
	p.FormatRules[key] = value
}

// GetFormatRule retrieveth a formatting rule by key.
func (p *Protocol) GetFormatRule(key string) (string, bool) {
	value, exists := p.FormatRules[key]
	return value, exists
}
