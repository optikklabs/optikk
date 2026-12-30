package cmd

import (
	"fmt"
	"io"
	"time"

	"github.com/optikklabs/optikk/v2/internal/apiclient"
	"github.com/optikklabs/optikk/v2/internal/clierr"
	"github.com/spf13/cobra"
)

func newStatusCmd(app *App) *cobra.Command {
	return &cobra.Command{
		Use:   "status",
		Short: "Check gRPC reachability, session, and available updates",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			doc := statusDoc{
				API:     checkAPI(cmd, app),
				Session: currentSession(app).doc(),
				Version: checkVersion(cmd, app),
			}
			return writeResult(cmd, app, doc, func(w io.Writer) {
				_, _ = fmt.Fprintf(w, "API\n")
				printAPIStatus(w, doc.API)
				_, _ = fmt.Fprintf(w, "\nSession\n")
				printSession(w, app, "  ")
				_, _ = fmt.Fprintf(w, "\nVersion\n")
				printVersionStatus(w, doc.Version)
			})
		},
	}
}

type statusDoc struct {
	API     apiStatus     `json:"api"`
	Session sessionDoc    `json:"session"`
	Version versionStatus `json:"version"`
}

type apiStatus struct {
	Addr      string `json:"grpc_addr,omitempty"`
	Reachable bool   `json:"reachable"`
	LatencyMs int64  `json:"latency_ms,omitempty"`
	Error     string `json:"error,omitempty"`
	Hint      string `json:"hint,omitempty"`
}

type versionStatus struct {
	Current         string `json:"current"`
	Latest          string `json:"latest,omitempty"`
	UpdateAvailable bool   `json:"update_available"`
	DevBuild        bool   `json:"dev_build,omitempty"`
	Error           string `json:"error,omitempty"`
}

func checkAPI(cmd *cobra.Command, app *App) apiStatus {
	target, err := app.API()
	if err != nil {
		return apiStatus{Error: err.Error()}
	}
	st := apiStatus{Addr: target}
	start := time.Now()
	if err := apiclient.Ping(cmd.Context(), target); err != nil {
		st.Error = err.Error()
		st.Hint = clierr.Hint(err)
		return st
	}
	st.Reachable = true
	st.LatencyMs = time.Since(start).Milliseconds()
	return st
}

func printAPIStatus(out io.Writer, st apiStatus) {
	switch {
	case st.Addr == "":
		_, _ = fmt.Fprintf(out, "  ✗ no usable gRPC address configured\n    %s\n", st.Error)
	case !st.Reachable:
		_, _ = fmt.Fprintf(out, "  ✗ %s unreachable\n    %s\n", st.Addr, st.Error)
		if st.Hint != "" {
			_, _ = fmt.Fprintf(out, "    %s\n", st.Hint)
		}
	default:
		_, _ = fmt.Fprintf(out, "  ✓ %s (%dms)\n", st.Addr, st.LatencyMs)
	}
}

func printVersionStatus(out io.Writer, st versionStatus) {
	switch {
	case st.Error != "":
		_, _ = fmt.Fprintf(out, "  %s (update check failed: %s)\n", st.Current, st.Error)
	case st.DevBuild:
		_, _ = fmt.Fprintf(out, "  %s (dev build; latest %s)\n", st.Current, st.Latest)
	case st.UpdateAvailable:
		_, _ = fmt.Fprintf(out, "  %s → %s available (run: optikk update)\n", st.Current, st.Latest)
	default:
		_, _ = fmt.Fprintf(out, "  ✓ %s (up to date)\n", st.Current)
	}
}
