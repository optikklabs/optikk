package cmd

import (
	"errors"
	"fmt"
	"os"
	"slices"
	"strconv"
	"strings"

	"github.com/optikklabs/optikk/v2/internal/clierr"
	"github.com/spf13/cobra"
)

// Execute runs the CLI and returns the process exit code. Failures are
// rendered on stderr — prose with an indented hint for humans, a single JSON
// envelope in agent mode — and the exit code follows the clierr taxonomy.
// exitCodeError carries a non-zero exit code for commands (like `status`)
// that already printed a complete report to stdout.
type exitCodeError struct{ code int }

func (e exitCodeError) Error() string { return fmt.Sprintf("exit status %d", e.code) }

func Execute() int {
	app := &App{}
	root := newRootCmd(app)
	err := executeRoot(root)
	if err == nil {
		return 0
	}
	var coded exitCodeError
	if errors.As(err, &coded) {
		return coded.code
	}

	if agentModeForErrors(app) {
		clierr.RenderJSON(os.Stderr, err)
	} else {
		fmt.Fprintln(os.Stderr, "error:", err)
		if hint := clierr.Hint(err); hint != "" {
			fmt.Fprintln(os.Stderr, " ", hint)
		}
	}
	return clierr.ExitCode(err)
}

func executeRoot(root *cobra.Command) error {
	cmd, err := root.ExecuteC()
	return classifyUsageError(cmd, err)
}

// classifyUsageError maps Cobra's own invocation errors (arg counts, required
// flags, unknown subcommands) to clierr.Usage so they exit 2 consistently.
func classifyUsageError(cmd *cobra.Command, err error) error {
	if err == nil {
		return nil
	}
	var existing *clierr.Error
	if errors.As(err, &existing) {
		return err
	}
	msg := err.Error()
	if strings.HasPrefix(msg, "accepts ") ||
		strings.HasPrefix(msg, "requires ") ||
		strings.HasPrefix(msg, "unknown command ") ||
		strings.HasPrefix(msg, "required flag(s) ") {
		path := "optikk"
		if cmd != nil {
			path = cmd.CommandPath()
		}
		return clierr.New(clierr.Usage, msg, "run: "+path+" --help")
	}
	return err
}

// agentModeForErrors decides how to render a failure. App.AgentMode is
// authoritative once PersistentPreRunE has run, but flag-parse failures occur
// before that, so fall back to scanning the raw args and environment.
func agentModeForErrors(app *App) bool {
	if app.AgentMode {
		return true
	}
	if v, err := strconv.ParseBool(strings.TrimSpace(os.Getenv("OPTIKK_AGENT"))); err == nil && v {
		return true
	}
	return slices.ContainsFunc(os.Args[1:], func(arg string) bool {
		if arg == "--agent" {
			return true
		}
		if val, ok := strings.CutPrefix(arg, "--agent="); ok {
			b, err := strconv.ParseBool(val)
			return err == nil && b
		}
		return false
	})
}

// wireUsageErrors classifies cobra's own flag failures as usage errors so
// they exit 2 like every other bad invocation.
func wireUsageErrors(root *cobra.Command) {
	root.SetFlagErrorFunc(func(cmd *cobra.Command, err error) error {
		return clierr.New(clierr.Usage, err.Error(), "run: "+cmd.CommandPath()+" --help")
	})
}
