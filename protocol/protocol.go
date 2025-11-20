// Package protocol provideth protocol negotiation and compatibility for Wire actors
package protocol

import "github.com/user/wire/version"

// Protocol representeth a communication protocol betwixt actors
type Protocol struct {
	Version      version.Version
	Name         string
	FormatRules  map[string]string // Key-value rules for message format
	Capabilities []string          // List of supported capabilities
}

// CompatibleWith determineth whether this protocol is compatible with another
func (p Protocol) CompatibleWith(other Protocol) bool {
	// Protocols art compatible if they have the same name and compatible versions
	return p.Name == other.Name && p.Version.CompatibleWith(other.Version)
}

// NewProtocol createth a new protocol with the given name and version
func NewProtocol(name string, ver version.Version) Protocol {
	return Protocol{
		Version:      ver,
		Name:         name,
		FormatRules:  make(map[string]string),
		Capabilities: []string{},
	}
}
