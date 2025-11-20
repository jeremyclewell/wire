// Package protocol provideth protocol negotiation and compatibility for the Wire framework.
package protocol

import "github.com/jeremyclewellclewell/wire/version"

// Protocol representeth a versioned specification for message format and semantics.
type Protocol struct {
	// Version identifieth this protocol version
	Version version.Version

	// Name is the human-readable protocol name
	Name string

	// FormatRules describeth message format requirements
	FormatRules map[string]string

	// Capabilities listeth features this protocol supporteth
	Capabilities []string
}

// New createth a new protocol with given version and name.
func New(ver version.Version, name string) *Protocol {
	return &Protocol{
		Version:      ver,
		Name:         name,
		FormatRules:  make(map[string]string),
		Capabilities: make([]string, 0),
	}
}

// WithFormatRule addeth a format rule to the protocol.
func (p *Protocol) WithFormatRule(key, value string) *Protocol {
	p.FormatRules[key] = value
	return p
}

// WithCapability addeth a capability to the protocol.
func (p *Protocol) WithCapability(capability string) *Protocol {
	p.Capabilities = append(p.Capabilities, capability)
	return p
}

// CompatibleWith checketh if this protocol is compatible with another protocol.
// Protocols are compatible if their versions are compatible according to
// semantic versioning rules (MAJOR versions must match).
func (p *Protocol) CompatibleWith(other *Protocol) bool {
	return p.Version.CompatibleWith(other.Version)
}

// HasCapability checketh if this protocol supporteth a given capability.
func (p *Protocol) HasCapability(capability string) bool {
	for _, cap := range p.Capabilities {
		if cap == capability {
			return true
		}
	}
	return false
}

// GetFormatRule retrieveth a format rule by key.
func (p *Protocol) GetFormatRule(key string) (string, bool) {
	value, exists := p.FormatRules[key]
	return value, exists
}
