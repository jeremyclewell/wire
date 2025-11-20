package version

import "testing"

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
			name:     "zero version",
			version:  Version{Major: 0, Minor: 0, Build: 0},
			expected: "0.0.0",
		},
		{
			name:     "large numbers",
			version:  Version{Major: 10, Minor: 20, Build: 100},
			expected: "10.20.100",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := tt.version.String()
			if result != tt.expected {
				t.Errorf("Version.String() = %v, want %v", result, tt.expected)
			}
		})
	}
}

func TestCompatibleWith(t *testing.T) {
	tests := []struct {
		name       string
		v1         Version
		v2         Version
		compatible bool
	}{
		{
			name:       "same version",
			v1:         Version{Major: 1, Minor: 0, Build: 0},
			v2:         Version{Major: 1, Minor: 0, Build: 0},
			compatible: true,
		},
		{
			name:       "different minor version",
			v1:         Version{Major: 1, Minor: 0, Build: 0},
			v2:         Version{Major: 1, Minor: 1, Build: 0},
			compatible: true,
		},
		{
			name:       "different build version",
			v1:         Version{Major: 1, Minor: 0, Build: 0},
			v2:         Version{Major: 1, Minor: 0, Build: 5},
			compatible: true,
		},
		{
			name:       "different major version",
			v1:         Version{Major: 1, Minor: 0, Build: 0},
			v2:         Version{Major: 2, Minor: 0, Build: 0},
			compatible: false,
		},
		{
			name:       "all different but same major",
			v1:         Version{Major: 1, Minor: 5, Build: 10},
			v2:         Version{Major: 1, Minor: 3, Build: 2},
			compatible: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := tt.v1.CompatibleWith(tt.v2)
			if result != tt.compatible {
				t.Errorf("CompatibleWith() = %v, want %v", result, tt.compatible)
			}
		})
	}
}
