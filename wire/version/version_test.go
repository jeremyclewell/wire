package version_test

import (
	"testing"

	"github.com/jeremyclewell/wire/version"
)

func TestNew(t *testing.T) {
	tests := []struct {
		name          string
		major, minor, build int
		want          version.Version
	}{
		{
			name:  "basic version",
			major: 1, minor: 2, build: 3,
			want: version.Version{Major: 1, Minor: 2, Build: 3},
		},
		{
			name:  "zero version",
			major: 0, minor: 0, build: 0,
			want: version.Version{Major: 0, Minor: 0, Build: 0},
		},
		{
			name:  "large version numbers",
			major: 10, minor: 20, build: 300,
			want: version.Version{Major: 10, Minor: 20, Build: 300},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := version.New(tt.major, tt.minor, tt.build)
			if got != tt.want {
				t.Errorf("New() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestParse(t *testing.T) {
	tests := []struct {
		name    string
		input   string
		want    version.Version
		wantErr bool
	}{
		{
			name:    "valid version",
			input:   "1.2.3",
			want:    version.New(1, 2, 3),
			wantErr: false,
		},
		{
			name:    "zero version",
			input:   "0.0.0",
			want:    version.New(0, 0, 0),
			wantErr: false,
		},
		{
			name:    "large numbers",
			input:   "10.20.300",
			want:    version.New(10, 20, 300),
			wantErr: false,
		},
		{
			name:    "invalid format - too few parts",
			input:   "1.2",
			wantErr: true,
		},
		{
			name:    "invalid format - too many parts",
			input:   "1.2.3.4",
			wantErr: true,
		},
		{
			name:    "invalid major",
			input:   "a.2.3",
			wantErr: true,
		},
		{
			name:    "invalid minor",
			input:   "1.b.3",
			wantErr: true,
		},
		{
			name:    "invalid build",
			input:   "1.2.c",
			wantErr: true,
		},
		{
			name:    "negative numbers",
			input:   "-1.2.3",
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := version.Parse(tt.input)
			if (err != nil) != tt.wantErr {
				t.Errorf("Parse() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if !tt.wantErr && got != tt.want {
				t.Errorf("Parse() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestString(t *testing.T) {
	tests := []struct {
		name string
		v    version.Version
		want string
	}{
		{
			name: "basic version",
			v:    version.New(1, 2, 3),
			want: "1.2.3",
		},
		{
			name: "zero version",
			v:    version.New(0, 0, 0),
			want: "0.0.0",
		},
		{
			name: "large numbers",
			v:    version.New(10, 20, 300),
			want: "10.20.300",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := tt.v.String()
			if got != tt.want {
				t.Errorf("String() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestCompatibleWith(t *testing.T) {
	tests := []struct {
		name  string
		v     version.Version
		other version.Version
		want  bool
	}{
		{
			name:  "same version",
			v:     version.New(1, 2, 3),
			other: version.New(1, 2, 3),
			want:  true,
		},
		{
			name:  "same major, higher minor",
			v:     version.New(1, 3, 0),
			other: version.New(1, 2, 0),
			want:  true,
		},
		{
			name:  "same major, lower minor",
			v:     version.New(1, 1, 0),
			other: version.New(1, 2, 0),
			want:  false,
		},
		{
			name:  "different major version",
			v:     version.New(2, 0, 0),
			other: version.New(1, 0, 0),
			want:  false,
		},
		{
			name:  "different major version reverse",
			v:     version.New(1, 0, 0),
			other: version.New(2, 0, 0),
			want:  false,
		},
		{
			name:  "same major and minor, different build",
			v:     version.New(1, 2, 5),
			other: version.New(1, 2, 3),
			want:  true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := tt.v.CompatibleWith(tt.other)
			if got != tt.want {
				t.Errorf("CompatibleWith() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestCompare(t *testing.T) {
	tests := []struct {
		name  string
		v     version.Version
		other version.Version
		want  int
	}{
		{
			name:  "equal versions",
			v:     version.New(1, 2, 3),
			other: version.New(1, 2, 3),
			want:  0,
		},
		{
			name:  "greater major",
			v:     version.New(2, 0, 0),
			other: version.New(1, 9, 9),
			want:  1,
		},
		{
			name:  "lesser major",
			v:     version.New(1, 9, 9),
			other: version.New(2, 0, 0),
			want:  -1,
		},
		{
			name:  "same major, greater minor",
			v:     version.New(1, 3, 0),
			other: version.New(1, 2, 9),
			want:  1,
		},
		{
			name:  "same major, lesser minor",
			v:     version.New(1, 2, 9),
			other: version.New(1, 3, 0),
			want:  -1,
		},
		{
			name:  "same major and minor, greater build",
			v:     version.New(1, 2, 5),
			other: version.New(1, 2, 3),
			want:  1,
		},
		{
			name:  "same major and minor, lesser build",
			v:     version.New(1, 2, 3),
			other: version.New(1, 2, 5),
			want:  -1,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := tt.v.Compare(tt.other)
			if got != tt.want {
				t.Errorf("Compare() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestEquals(t *testing.T) {
	tests := []struct {
		name  string
		v     version.Version
		other version.Version
		want  bool
	}{
		{
			name:  "equal versions",
			v:     version.New(1, 2, 3),
			other: version.New(1, 2, 3),
			want:  true,
		},
		{
			name:  "different major",
			v:     version.New(2, 2, 3),
			other: version.New(1, 2, 3),
			want:  false,
		},
		{
			name:  "different minor",
			v:     version.New(1, 3, 3),
			other: version.New(1, 2, 3),
			want:  false,
		},
		{
			name:  "different build",
			v:     version.New(1, 2, 4),
			other: version.New(1, 2, 3),
			want:  false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := tt.v.Equals(tt.other)
			if got != tt.want {
				t.Errorf("Equals() = %v, want %v", got, tt.want)
			}
		})
	}
}
