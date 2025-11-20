package version

import "testing"

func TestVersionString(t *testing.T) {
	tests := []struct {
		name     string
		version  Version
		expected string
	}{
		{"Simple version", Version{1, 2, 3}, "1.2.3"},
		{"Zero version", Version{0, 0, 0}, "0.0.0"},
		{"Large numbers", Version{10, 20, 30}, "10.20.30"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.version.String(); got != tt.expected {
				t.Errorf("Version.String() = %v, want %v", got, tt.expected)
			}
		})
	}
}

func TestVersionCompatibleWith(t *testing.T) {
	tests := []struct {
		name       string
		version    Version
		other      Version
		compatible bool
	}{
		{"Same major compatible", Version{1, 0, 0}, Version{1, 5, 10}, true},
		{"Different major incompatible", Version{1, 0, 0}, Version{2, 0, 0}, false},
		{"Same version compatible", Version{1, 2, 3}, Version{1, 2, 3}, true},
		{"Different minor same major compatible", Version{1, 2, 0}, Version{1, 3, 0}, true},
		{"Zero major compatible", Version{0, 1, 0}, Version{0, 2, 0}, true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.version.CompatibleWith(tt.other); got != tt.compatible {
				t.Errorf("Version.CompatibleWith() = %v, want %v", got, tt.compatible)
			}
		})
	}
}
