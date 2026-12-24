package cmd

import (
	"encoding/json"
	"fmt"
	"io"
	"net/url"
	"os"
	"strconv"

	"github.com/optikklabs/optikk/internal/clierr"
	"github.com/optikklabs/optikk/internal/output"
	"github.com/optikklabs/optikk/internal/queryclient"
	"github.com/spf13/cobra"
)

// readJSONInput reads one JSON document from a file, or stdin when file is
// "-". Decoding before the request catches malformed payloads locally and
// prevents accidentally accepting a second trailing document.
func readJSONInput(cmd *cobra.Command, file string) (any, error) {
	var (
		r       io.Reader
		closeFn func() error
	)
	if file == "-" {
		r = cmd.InOrStdin()
	} else {
		f, err := os.Open(file)
		if err != nil {
			return nil, fmt.Errorf("open JSON input: %w", err)
		}
		r, closeFn = f, f.Close
	}
	if closeFn != nil {
		defer func() { _ = closeFn() }()
	}

	dec := json.NewDecoder(r)
	dec.UseNumber()
	var value any
	if err := dec.Decode(&value); err != nil {
		return nil, fmt.Errorf("decode JSON input: %w", err)
	}
	var trailing any
	if err := dec.Decode(&trailing); err != io.EOF {
		if err == nil {
			return nil, fmt.Errorf("decode JSON input: expected one JSON document")
		}
		return nil, fmt.Errorf("decode JSON input: %w", err)
	}
	return value, nil
}

func rangeValues(startMs, endMs int64) url.Values {
	return url.Values{
		"startTime": {strconv.FormatInt(startMs, 10)},
		"endTime":   {strconv.FormatInt(endMs, 10)},
	}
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
	result, err := request(client)
	if err != nil {
		return err
	}
	return resolveOutput(cmd, app).WriteJSON(result)
}

func requireConfirmation(yes bool, noun string) error {
	if yes {
		return nil
	}
	return clierr.New(clierr.Usage, "refusing to delete "+noun+" without confirmation", "re-run with --yes")
}

// dryRun prints the planned mutating request without issuing any network call.
func dryRun(cmd *cobra.Command, app *App, method, path string, body any) error {
	doc := map[string]any{
		"dry_run": true,
		"method":  method,
		"path":    path,
	}
	if body != nil {
		doc["body"] = body
	}
	ow := resolveOutput(cmd, app)
	if ow.Format == output.FormatJSON || ow.Format == output.FormatYAML {
		return writeResult(cmd, app, doc, func(io.Writer) {})
	}
	_, err := fmt.Fprintf(cmd.ErrOrStderr(), "[dry-run] %s %s\n", method, path)
	return err
}
