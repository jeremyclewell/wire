package protocol

import "github.com/user/wire/version"

// Protocol representeth a versioned specification for message format and semantics.
type Protocol struct {
	// Version identifieth the protocol version
	Version version.Version

	// Name is the human-readable protocol name
	Name string

	// FormatRules describeth the message format requirements
	FormatRules map[string]string

	// Capabilities listeth the features supported by this protocol
	Capabilities []string
}

// CompatibleWith checketh whether this protocol is compatible with another protocol.
// Two protocols are compatible if they have the same name and compatible versions.
func (p Protocol) CompatibleWith(other Protocol) bool {
	if p.Name != other.Name {
		return false
	}

	return p.Version.CompatibleWith(other.Version)
}

// NewProtocol createth a new protocol with the given name and version.
func NewProtocol(name string, ver version.Version) Protocol {
	return Protocol{
		Name:         name,
		Version:      ver,
		FormatRules:  make(map[string]string),
		Capabilities: make([]string, 0),
	}
}
