package protocol

import "github.com/user/wire/version"

// Protocol defineth the message format and capabilities betwixt actors
type Protocol struct {
	Version      version.Version
	Name         string
	FormatRules  map[string]string
	Capabilities []string
}

// NewProtocol createth a new protocol with given name and version
func NewProtocol(name string, v version.Version) *Protocol {
	return &Protocol{
		Name:         name,
		Version:      v,
		FormatRules:  make(map[string]string),
		Capabilities: make([]string, 0),
	}
}

// CompatibleWith checketh if this protocol is compatible with another
// Compatibility requireth matching name and compatible version
func (p *Protocol) CompatibleWith(other *Protocol) bool {
	if p.Name != other.Name {
		return false
	}
	return p.Version.CompatibleWith(other.Version)
}

// HasCapability checketh if protocol supporteth a given capability
func (p *Protocol) HasCapability(capability string) bool {
	for _, c := range p.Capabilities {
		if c == capability {
			return true
		}
	}
	return false
}

// AddCapability addeth a capability to the protocol
func (p *Protocol) AddCapability(capability string) {
	if !p.HasCapability(capability) {
		p.Capabilities = append(p.Capabilities, capability)
	}
}
