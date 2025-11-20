package version

import (
	"testing"
)

func TestParse(t *testing.T) {
	tests := []struct {
		name    string
		input   string
		want    Version
		wantErr bool
	}{
		{
			name:  "valid version",
			input: "1.2.3",
			want:  Version{Major: 1, Minor: 2, Build: 3},
		},
		{
			name:  "zero version",
			input: "0.0.0",
			want:  Version{Major: 0, Minor: 0, Build: 0},
		},
		{
			name:  "large numbers",
			input: "10.20.30",
			want:  Version{Major: 10, Minor: 20, Build: 30},
		},
		{
			name:    "invalid format - missing components",
			input:   "1.2",
			wantErr: true,
		},
		{
			name:    "invalid format - too many components",
			input:   "1.2.3.4",
			wantErr: true,
		},
		{
			name:    "invalid format - non-numeric major",
			input:   "a.2.3",
			wantErr: true,
		},
		{
			name:    "invalid format - non-numeric minor",
			input:   "1.b.3",
			wantErr: true,
		},
		{
			name:    "invalid format - non-numeric build",
			input:   "1.2.c",
			wantErr: true,
		},
		{
			name:    "invalid format - negative major",
			input:   "-1.2.3",
			wantErr: true,
		},
		{
			name:    "invalid format - negative minor",
			input:   "1.-2.3",
			wantErr: true,
		},
		{
			name:    "invalid format - negative build",
			input:   "1.2.-3",
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := Parse(tt.input)
			if (err != nil) != tt.wantErr {
				t.Errorf("Parse() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if !tt.wantErr && !got.Equals(tt.want) {
				t.Errorf("Parse() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestVersion_String(t *testing.T) {
	tests := []struct {
		name    string
		version Version
		want    string
	}{
		{
			name:    "standard version",
			version: Version{Major: 1, Minor: 2, Build: 3},
			want:    "1.2.3",
		},
		{
			name:    "zero version",
			version: Version{Major: 0, Minor: 0, Build: 0},
			want:    "0.0.0",
		},
		{
			name:    "large numbers",
			version: Version{Major: 100, Minor: 200, Build: 300},
			want:    "100.200.300",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.version.String(); got != tt.want {
				t.Errorf("String() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestVersion_CompatibleWith(t *testing.T) {
	tests := []struct {
		name  string
		v     Version
		other Version
		want  bool
	}{
		{
			name:  "same version",
			v:     Version{Major: 1, Minor: 2, Build: 3},
			other: Version{Major: 1, Minor: 2, Build: 3},
			want:  true,
		},
		{
			name:  "same major, different minor",
			v:     Version{Major: 1, Minor: 2, Build: 0},
			other: Version{Major: 1, Minor: 3, Build: 0},
			want:  true,
		},
		{
			name:  "same major, different build",
			v:     Version{Major: 1, Minor: 2, Build: 3},
			other: Version{Major: 1, Minor: 2, Build: 4},
			want:  true,
		},
		{
			name:  "different major",
			v:     Version{Major: 1, Minor: 2, Build: 3},
			other: Version{Major: 2, Minor: 2, Build: 3},
			want:  false,
		},
		{
			name:  "major version 0 vs 1",
			v:     Version{Major: 0, Minor: 5, Build: 0},
			other: Version{Major: 1, Minor: 0, Build: 0},
			want:  false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.v.CompatibleWith(tt.other); got != tt.want {
				t.Errorf("CompatibleWith() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestVersion_Compare(t *testing.T) {
	tests := []struct {
		name  string
		v     Version
		other Version
		want  int
	}{
		{
			name:  "equal versions",
			v:     Version{Major: 1, Minor: 2, Build: 3},
			other: Version{Major: 1, Minor: 2, Build: 3},
			want:  0,
		},
		{
			name:  "less major",
			v:     Version{Major: 1, Minor: 2, Build: 3},
			other: Version{Major: 2, Minor: 2, Build: 3},
			want:  -1,
		},
		{
			name:  "greater major",
			v:     Version{Major: 2, Minor: 2, Build: 3},
			other: Version{Major: 1, Minor: 2, Build: 3},
			want:  1,
		},
		{
			name:  "less minor",
			v:     Version{Major: 1, Minor: 1, Build: 3},
			other: Version{Major: 1, Minor: 2, Build: 3},
			want:  -1,
		},
		{
			name:  "greater minor",
			v:     Version{Major: 1, Minor: 3, Build: 3},
			other: Version{Major: 1, Minor: 2, Build: 3},
			want:  1,
		},
		{
			name:  "less build",
			v:     Version{Major: 1, Minor: 2, Build: 2},
			other: Version{Major: 1, Minor: 2, Build: 3},
			want:  -1,
		},
		{
			name:  "greater build",
			v:     Version{Major: 1, Minor: 2, Build: 4},
			other: Version{Major: 1, Minor: 2, Build: 3},
			want:  1,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.v.Compare(tt.other); got != tt.want {
				t.Errorf("Compare() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestVersion_Equals(t *testing.T) {
	tests := []struct {
		name  string
		v     Version
		other Version
		want  bool
	}{
		{
			name:  "equal versions",
			v:     Version{Major: 1, Minor: 2, Build: 3},
			other: Version{Major: 1, Minor: 2, Build: 3},
			want:  true,
		},
		{
			name:  "different major",
			v:     Version{Major: 1, Minor: 2, Build: 3},
			other: Version{Major: 2, Minor: 2, Build: 3},
			want:  false,
		},
		{
			name:  "different minor",
			v:     Version{Major: 1, Minor: 2, Build: 3},
			other: Version{Major: 1, Minor: 3, Build: 3},
			want:  false,
		},
		{
			name:  "different build",
			v:     Version{Major: 1, Minor: 2, Build: 3},
			other: Version{Major: 1, Minor: 2, Build: 4},
			want:  false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.v.Equals(tt.other); got != tt.want {
				t.Errorf("Equals() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestVersion_LessThan(t *testing.T) {
	tests := []struct {
		name  string
		v     Version
		other Version
		want  bool
	}{
		{
			name:  "less major",
			v:     Version{Major: 1, Minor: 2, Build: 3},
			other: Version{Major: 2, Minor: 2, Build: 3},
			want:  true,
		},
		{
			name:  "equal versions",
			v:     Version{Major: 1, Minor: 2, Build: 3},
			other: Version{Major: 1, Minor: 2, Build: 3},
			want:  false,
		},
		{
			name:  "greater minor",
			v:     Version{Major: 1, Minor: 3, Build: 3},
			other: Version{Major: 1, Minor: 2, Build: 3},
			want:  false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.v.LessThan(tt.other); got != tt.want {
				t.Errorf("LessThan() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestVersion_GreaterThan(t *testing.T) {
	tests := []struct {
		name  string
		v     Version
		other Version
		want  bool
	}{
		{
			name:  "greater major",
			v:     Version{Major: 2, Minor: 2, Build: 3},
			other: Version{Major: 1, Minor: 2, Build: 3},
			want:  true,
		},
		{
			name:  "equal versions",
			v:     Version{Major: 1, Minor: 2, Build: 3},
			other: Version{Major: 1, Minor: 2, Build: 3},
			want:  false,
		},
		{
			name:  "less minor",
			v:     Version{Major: 1, Minor: 1, Build: 3},
			other: Version{Major: 1, Minor: 2, Build: 3},
			want:  false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.v.GreaterThan(tt.other); got != tt.want {
				t.Errorf("GreaterThan() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestNew(t *testing.T) {
	v := New(1, 2, 3)
	if v.Major != 1 || v.Minor != 2 || v.Build != 3 {
		t.Errorf("New() = %v, want Version{Major:1, Minor:2, Build:3}", v)
	}
}
