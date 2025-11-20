// Package protocol provideth protocol negotiation and version management
// for the Wire framework. Protocols defineth how messages are formatted
// and exchanged betwixt actors.
package protocol

import "github.com/user/wire/version"

// Protocol representeth a versioned message format specification.
// Actors useth protocols to negotiate compatible communication formats.
type Protocol struct {
	// Version identifyeth this protocol's version.
	Version version.Version

	// Name identifyeth this protocol (e.g., "wire-text", "wire-json").
	Name string

	// FormatRules describeth the message format requirements.
	FormatRules string

	// Capabilities listeth optional features this protocol supporteth.
	Capabilities []string
}

// CompatibleWith determineth if two protocols can communicate.
// Protocols are compatible if they hath the same name and compatible versions.
func (p Protocol) CompatibleWith(other Protocol) bool {
	if p.Name != other.Name {
		return false
	}
	return p.Version.CompatibleWith(other.Version)
}
