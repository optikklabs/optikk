package cmd

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
	"strconv"

	"github.com/optikklabs/optikk/v2/internal/clierr"
	"github.com/optikklabs/optikk/v2/internal/output"
	"github.com/optikklabs/optikk/v2/internal/queryclient"
	"github.com/spf13/cobra"
)

func readJSONInto(cmd *cobra.Command, file string, out any) error {
	var (
		r       io.Reader
		closeFn func() error
	)
	if file == "-" {
		r = cmd.InOrStdin()
	} else {
		f, err := os.Open(file)
		if err != nil {
			return fmt.Errorf("open JSON input: %w", err)
		}
		r, closeFn = f, f.Close
	}
	if closeFn != nil {
		defer func() { _ = closeFn() }()
	}

	dec := json.NewDecoder(r)
	if err := dec.Decode(out); err != nil {
		return jsonUsageErr(err.Error())
	}
	var trailing any
	if err := dec.Decode(&trailing); err != io.EOF {
		if err == nil {
			return jsonUsageErr("expected one JSON document")
		}
		return jsonUsageErr(err.Error())
	}
	return nil
}

func jsonUsageErr(msg string) error {
	return clierr.New(clierr.Usage, "decode JSON input: "+msg, "")
}

func parsePositiveID(raw string) (int64, error) {
	id, err := strconv.ParseInt(raw, 10, 64)
	if err != nil || id <= 0 {
		return 0, clierr.New(clierr.Usage, "id must be a positive integer", "pass an ID such as 42")
	}
	return id, nil
}

func writeJSONRequest(cmd *cobra.Command, app *App, request func(*queryclient.Client) (any, error)) error {
	client, err := resolveClient(cmd, app)
	if err != nil {
		return err
	}
	defer func() { _ = client.Close() }()
	result, err := request(client)
	if err != nil {
		return err
	}
	return resolveOutput(cmd, app).WriteDocument(result)
}

func requireConfirmation(yes bool, noun string) error {
	if yes {
		return nil
	}
	return clierr.New(clierr.Usage, "refusing to delete "+noun+" without confirmation", "re-run with --yes")
}

func dryRun(cmd *cobra.Command, app *App, rpc string, body any) error {
	doc := map[string]any{
		"dry_run": true,
		"rpc":     rpc,
	}
	if body != nil {
		doc["request"] = body
	}
	ow := resolveOutput(cmd, app)
	if ow.Format == output.FormatJSON || ow.Format == output.FormatYAML {
		return writeResult(cmd, app, doc, func(io.Writer) {})
	}
	_, err := fmt.Fprintf(cmd.ErrOrStderr(), "[dry-run] %s\n", rpc)
	return err
}
