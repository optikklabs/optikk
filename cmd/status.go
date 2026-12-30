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
		Short: "Check gRPC reachability and session",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			doc := statusDoc{
				API:     checkAPI(cmd, app),
				Session: currentSession(app).doc(),
			}
			if err := writeResult(cmd, app, doc, func(w io.Writer) {
				_, _ = fmt.Fprintf(w, "API\n")
				printAPIStatus(w, doc.API)
				_, _ = fmt.Fprintf(w, "\nSession\n")
				printSession(w, app, "  ")
			}); err != nil {
				return err
			}
			if doc.API.Addr == "" {
				return exitCodeError{code: 2}
			}
			if !doc.API.Reachable {
				return exitCodeError{code: 4}
			}
			return nil
		},
	}
}

type statusDoc struct {
	API     apiStatus  `json:"api"`
	Session sessionDoc `json:"session"`
}

type apiStatus struct {
	Addr      string `json:"grpc_addr,omitempty"`
	Reachable bool   `json:"reachable"`
	LatencyMs int64  `json:"latency_ms,omitempty"`
	Error     string `json:"error,omitempty"`
	Hint      string `json:"hint,omitempty"`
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
