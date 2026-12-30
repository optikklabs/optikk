package cmd

import (
	"encoding/json"
	"io"
	"time"

	"github.com/optikklabs/optikk/v2/internal/apiclient"
	"github.com/optikklabs/optikk/v2/internal/clitime"
	"github.com/optikklabs/optikk/v2/internal/output"
	"github.com/optikklabs/optikk/v2/internal/queryclient"
	"github.com/spf13/cobra"
)

func resolveClient(cmd *cobra.Command, app *App) (*queryclient.Client, error) {
	target, err := app.API()
	if err != nil {
		return nil, err
	}
	token, err := resolveToken(cmd, app)
	if err != nil {
		return nil, err
	}
	return queryclient.New(target, token, app.Cfg.TenantID), nil
}

func resolveToken(cmd *cobra.Command, app *App) (string, error) {
	if app.Cfg.Token != "" {
		return app.Cfg.Token, nil
	}
	target, err := app.API()
	if err != nil {
		return "", err
	}
	return apiclient.EnsureAccessToken(cmd.Context(), target)
}

func resolveOutput(cmd *cobra.Command, app *App) *output.Writer {
	format := output.Resolve(app.Cfg.Output, app.AgentMode)
	ow := output.New(format, cmd.OutOrStdout())
	ow.Err = cmd.ErrOrStderr()
	ow.ColorMode = app.ColorMode
	ow.Fields = app.Fields
	return ow
}

func writeResult(cmd *cobra.Command, app *App, v any, human func(w io.Writer)) error {
	ow := resolveOutput(cmd, app)
	switch ow.Format {
	case output.FormatJSON:
		return ow.WriteDocument(v)
	case output.FormatYAML:
		return ow.WriteYAML(v)
	default:
		human(ow.Out)
		return nil
	}
}

func writeNDJSON(w io.Writer, v any) {
	_ = json.NewEncoder(w).Encode(v)
}

func addRangeFlags(cmd *cobra.Command, from, to *string) {
	cmd.Flags().StringVar(from, "from", "1h", "start time (1h, 15m, 7d, ISO8601, epoch-ms)")
	cmd.Flags().StringVar(to, "to", "now", "end time")
}

func setupRange(cmd *cobra.Command, app *App, from, to string) (*queryclient.Client, *output.Writer, int64, int64, error) {
	client, err := resolveClient(cmd, app)
	if err != nil {
		return nil, nil, 0, 0, err
	}
	startMs, endMs, err := clitime.ParseRange(from, to, time.Now())
	if err != nil {
		_ = client.Close()
		return nil, nil, 0, 0, err
	}
	return client, resolveOutput(cmd, app), startMs, endMs, nil
}
