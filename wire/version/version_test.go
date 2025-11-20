package version

import (
	"testing"
)

// TestVersionString verifyeth that Version.String() produceth correct MAJOR.MINOR.BUILD format.
func TestVersionString(t *testing.T) {
	tests := []struct {
		name     string
		version  Version
		expected string
	}{
		{
			name:     "simple version",
			version:  Version{Major: 1, Minor: 2, Build: 3},
			expected: "1.2.3",
		},
		{
			name:     "zero minor and build",
			version:  Version{Major: 2, Minor: 0, Build: 0},
			expected: "2.0.0",
		},
		{
			name:     "large version numbers",
			version:  Version{Major: 10, Minor: 25, Build: 100},
			expected: "10.25.100",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := tt.version.String()
			if result != tt.expected {
				t.Errorf("Version.String() = %q, want %q", result, tt.expected)
			}
		})
	}
}

// TestVersionCompatibleWith verifyeth semantic versioning compatibility rules.
// MAJOR version must match for compatibility, MINOR and BUILD need not match.
func TestVersionCompatibleWith(t *testing.T) {
	tests := []struct {
		name       string
		version    Version
		other      Version
		compatible bool
	}{
		{
			name:       "identical versions are compatible",
			version:    Version{1, 2, 3},
			other:      Version{1, 2, 3},
			compatible: true,
		},
		{
			name:       "same MAJOR, different MINOR - compatible",
			version:    Version{1, 2, 3},
			other:      Version{1, 5, 0},
			compatible: true,
		},
		{
			name:       "same MAJOR, different BUILD - compatible",
			version:    Version{1, 2, 3},
			other:      Version{1, 2, 10},
			compatible: true,
		},
		{
			name:       "different MAJOR - incompatible",
			version:    Version{1, 2, 3},
			other:      Version{2, 0, 0},
			compatible: false,
		},
		{
			name:       "MAJOR version 0 vs 1 - incompatible",
			version:    Version{0, 9, 5},
			other:      Version{1, 0, 0},
			compatible: false,
		},
		{
			name:       "same MAJOR=2, different MINOR - compatible",
			version:    Version{2, 1, 5},
			other:      Version{2, 0, 1},
			compatible: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := tt.version.CompatibleWith(tt.other)
			if result != tt.compatible {
				t.Errorf("Version{%d,%d,%d}.CompatibleWith(Version{%d,%d,%d}) = %v, want %v",
					tt.version.Major, tt.version.Minor, tt.version.Build,
					tt.other.Major, tt.other.Minor, tt.other.Build,
					result, tt.compatible)
			}

			// Test symmetry - compatibility should be symmetric
			resultReverse := tt.other.CompatibleWith(tt.version)
			if resultReverse != tt.compatible {
				t.Errorf("CompatibleWith is not symmetric: %v vs %v", result, resultReverse)
			}
		})
	}
}
