package cmd

import (
	"testing"
)

func TestLoginAndAuthLoginShareFlags(t *testing.T) {
	root := NewRootCmd()
	for _, path := range [][]string{{"login"}, {"auth", "login"}} {
		cmd := findCommand(root, path)
		if cmd == nil {
			t.Fatalf("command %v not registered", path)
		}
		if cmd.Flags().Lookup("no-launch-browser") == nil {
			t.Errorf("%v missing --no-launch-browser", path)
		}
		if cmd.Flags().Lookup("app-url") == nil {
			t.Errorf("%v missing --app-url", path)
		}
		if cmd.Flags().Lookup("password") != nil || cmd.Flags().Lookup("email") != nil {
			t.Errorf("%v should not expose legacy --email/--password flags", path)
		}
	}
	for _, path := range [][]string{
		{"auth", "list"},
		{"auth", "switch"},
		{"auth", "print-access-token"},
		{"auth", "logout"},
	} {
		if findCommand(root, path) == nil {
			t.Errorf("command %v not registered", path)
		}
	}
}
