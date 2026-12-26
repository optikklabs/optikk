package cmd

import (
	"testing"

	"github.com/spf13/cobra"
)

func TestWebParityCommandsAreRegistered(t *testing.T) {
	root := NewRootCmd()
	expected := [][]string{
		{"deployments", "compare"},
		{"dashboards", "widgets", "update"},
		{"notifications", "channels", "test"},
		{"notifications", "policies", "create"},
		{"llm", "datasets", "run"},
		{"llm", "evaluators", "update"},
		{"llm", "prompts", "set-status"},
		{"llm", "prompts", "delete"},
		{"llm", "provider-keys", "delete"},
		{"llm", "playground", "complete"},
		{"llm", "sessions", "get"},
		{"infra", "host-series"},
		{"monitors", "status-timeline"},
		{"saturation", "db-query-series"},
		{"services", "operation-baseline"},
		{"traces", "span-attributes"},
		{"errors", "overview"},
		{"metrics", "query-file"},
		{"users", "set-role"},
		{"auth", "change-password"},
	}

	for _, path := range expected {
		if command := findCommand(root, path); command == nil {
			t.Errorf("command %v is not registered", path)
		}
	}
}

func TestNewDestructiveCommandsRequireYesFlag(t *testing.T) {
	root := NewRootCmd()
	paths := [][]string{
		{"dashboards", "widgets", "delete"},
		{"notifications", "channels", "delete"},
		{"notifications", "policies", "delete"},
		{"notifications", "templates", "delete"},
		{"llm", "datasets", "delete"},
		{"llm", "evaluators", "delete"},
		{"llm", "prompts", "delete"},
		{"llm", "provider-keys", "delete"},
		{"users", "remove"},
	}
	for _, path := range paths {
		command := findCommand(root, path)
		if command == nil {
			t.Fatalf("command %v is not registered", path)
		}
		if command.Flags().Lookup("yes") == nil {
			t.Errorf("command %v has no --yes safeguard", path)
		}
	}
}

func findCommand(root interface{ Commands() []*cobra.Command }, path []string) *cobra.Command {
	var current *cobra.Command
	commands := root.Commands()
	for _, segment := range path {
		current = nil
		for _, command := range commands {
			if command.Name() == segment {
				current = command
				break
			}
		}
		if current == nil {
			return nil
		}
		commands = current.Commands()
	}
	return current
}
