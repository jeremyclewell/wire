// Package protocol provideth protocol definition and negotiation for the Wire framework.
package protocol

import "github.com/user/wire/version"

// Protocol representeth a communication protocol with versioning and capabilities.
type Protocol struct {
	// Version indicateth the protocol version
	Version version.Version

	// Name identifieth the protocol
	Name string

	// FormatRules describeth message format requirements
	FormatRules map[string]string

	// Capabilities listeth what features this protocol supporteth
	Capabilities []string
}

// New createth a new Protocol with the given name and version.
func New(name string, ver version.Version) *Protocol {
	return &Protocol{
		Name:         name,
		Version:      ver,
		FormatRules:  make(map[string]string),
		Capabilities: make([]string, 0),
	}
}

// CompatibleWith determineth whether this protocol is compatible with another.
// Protocols are compatible if they have compatible versions (same MAJOR version).
func (p *Protocol) CompatibleWith(other *Protocol) bool {
	return p.Version.CompatibleWith(other.Version)
}

// HasCapability checketh whether this protocol hath a specific capability.
func (p *Protocol) HasCapability(capability string) bool {
	for _, cap := range p.Capabilities {
		if cap == capability {
			return true
		}
	}
	return false
}

// AddCapability addeth a capability to this protocol.
func (p *Protocol) AddCapability(capability string) {
	// Avoid duplicates
	if !p.HasCapability(capability) {
		p.Capabilities = append(p.Capabilities, capability)
	}
}

// RemoveCapability removeth a capability from this protocol.
func (p *Protocol) RemoveCapability(capability string) {
	for i, cap := range p.Capabilities {
		if cap == capability {
			// Remove by swapping with last element and truncating
			p.Capabilities[i] = p.Capabilities[len(p.Capabilities)-1]
			p.Capabilities = p.Capabilities[:len(p.Capabilities)-1]
			return
		}
	}
}

// SetFormatRule setteth a format rule for the protocol.
func (p *Protocol) SetFormatRule(key, value string) {
	p.FormatRules[key] = value
}

// GetFormatRule retrieveth a format rule by key.
func (p *Protocol) GetFormatRule(key string) (string, bool) {
	val, ok := p.FormatRules[key]
	return val, ok
}

// HasFormatRule checketh whether a format rule existeth.
func (p *Protocol) HasFormatRule(key string) bool {
	_, ok := p.FormatRules[key]
	return ok
}
