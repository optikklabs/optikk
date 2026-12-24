package selfupdate

import "testing"

func TestIsHomebrewManaged(t *testing.T) {
	cases := []struct {
		path string
		want bool
	}{
		{"/opt/homebrew/Cellar/optikk/1.2.0/bin/optikk", true},
		{"/usr/local/Cellar/optikk/1.2.0/bin/optikk", true},
		{"/home/linuxbrew/.linuxbrew/Cellar/optikk/1.2.0/bin/optikk", true},
		{"/opt/homebrew/Caskroom/optikk/1.2.0/optikk", true},
		{"/usr/local/Caskroom/optikk/1.2.0/optikk", true},
		{"/home/linuxbrew/.linuxbrew/Caskroom/optikk/1.2.0/optikk", true},
		{"/usr/local/bin/optikk", false},
		{"/Users/dev/.local/bin/optikk", false},
	}
	for _, tc := range cases {
		if got := IsHomebrewManaged(tc.path); got != tc.want {
			t.Errorf("IsHomebrewManaged(%q) = %v, want %v", tc.path, got, tc.want)
		}
	}
}
