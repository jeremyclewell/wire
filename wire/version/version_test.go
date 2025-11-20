package version

import (
	"testing"
)

func TestVersionString(t *testing.T) {
	tests := []struct {
		name     string
		version  Version
		expected string
	}{
		{
			name:     "simple version",
			version:  New(1, 2, 3),
			expected: "1.2.3",
		},
		{
			name:     "zero version",
			version:  New(0, 0, 0),
			expected: "0.0.0",
		},
		{
			name:     "large numbers",
			version:  New(10, 20, 30),
			expected: "10.20.30",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := tt.version.String()
			if got != tt.expected {
				t.Errorf("String() = %q, want %q", got, tt.expected)
			}
		})
	}
}

func TestVersionCompatibleWith(t *testing.T) {
	tests := []struct {
		name       string
		v1         Version
		v2         Version
		compatible bool
	}{
		{
			name:       "same version is compatible",
			v1:         New(1, 2, 3),
			v2:         New(1, 2, 3),
			compatible: true,
		},
		{
			name:       "same major, different minor is compatible",
			v1:         New(1, 2, 3),
			v2:         New(1, 5, 0),
			compatible: true,
		},
		{
			name:       "same major, different build is compatible",
			v1:         New(1, 2, 3),
			v2:         New(1, 2, 9),
			compatible: true,
		},
		{
			name:       "different major is incompatible",
			v1:         New(1, 2, 3),
			v2:         New(2, 2, 3),
			compatible: false,
		},
		{
			name:       "v0 with same minor is compatible",
			v1:         New(0, 1, 0),
			v2:         New(0, 1, 5),
			compatible: true,
		},
		{
			name:       "v0 with different minor is incompatible",
			v1:         New(0, 1, 0),
			v2:         New(0, 2, 0),
			compatible: false,
		},
		{
			name:       "v0 compared to v1 is incompatible",
			v1:         New(0, 1, 0),
			v2:         New(1, 1, 0),
			compatible: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := tt.v1.CompatibleWith(tt.v2)
			if got != tt.compatible {
				t.Errorf("CompatibleWith() = %v, want %v", got, tt.compatible)
			}
			// Test symmetry
			gotReverse := tt.v2.CompatibleWith(tt.v1)
			if gotReverse != tt.compatible {
				t.Errorf("CompatibleWith() reverse = %v, want %v", gotReverse, tt.compatible)
			}
		})
	}
}
