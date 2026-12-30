package cmd

import (
	"fmt"
	"io"

	"github.com/spf13/cobra"
)

// version is the CLI version, overridable at build time via -ldflags.
var (
	version = "0.1.0-dev"
	commit  = "unknown"
	date    = "unknown"
)

type versionDoc struct {
	Version string `json:"version"`
	Commit  string `json:"commit"`
	Built   string `json:"built"`
}

func newVersionCmd(app *App) *cobra.Command {
	return &cobra.Command{
		Use:     "version",
		Aliases: []string{"v"},
		Short:   "Print build version information",
		Args:    cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			doc := versionDoc{Version: version, Commit: commit, Built: date}
			return writeResult(cmd, app, doc, func(w io.Writer) {
				_, _ = fmt.Fprintf(w, "optikk %s\ncommit %s\nbuilt  %s\n", doc.Version, doc.Commit, doc.Built)
			})
		},
	}
}
