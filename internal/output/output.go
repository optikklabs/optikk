// Package output formats CLI results as table, JSON, or YAML. It implements
// TTY auto-detection: table for interactive terminals, JSON when piped.
// --output / OPTIKK_OUTPUT override format; --color / NO_COLOR / FORCE_COLOR /
// TERM=dumb control ANSI color; --fields projects JSON/YAML responses.
package output

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"sort"
	"strings"
	"text/tabwriter"

	"github.com/optikklabs/optikk/internal/clierr"
	"go.yaml.in/yaml/v3"
)

// Format is the output serialization format.
type Format string

const (
	FormatTable Format = "table"
	FormatJSON  Format = "json"
	FormatYAML  Format = "yaml"
	FormatAuto  Format = "" // resolved at runtime
)

// Color mode values for --color.
const (
	ColorAuto   = "auto"
	ColorAlways = "always"
	ColorNever  = "never"
)

// Resolve determines the output format:
//  1. Explicit --output flag or OPTIKK_OUTPUT env (highest priority)
//  2. --agent flag → json
//  3. TTY detection: terminal → table, piped → json
func Resolve(explicit string, isAgent bool) Format {
	if explicit != "" {
		return Format(strings.ToLower(explicit))
	}
	if isAgent {
		return FormatJSON
	}
	if isTerminal(os.Stdout) {
		return FormatTable
	}
	return FormatJSON
}

// ValidateColorMode checks a --color flag value.
func ValidateColorMode(mode string) error {
	switch strings.ToLower(strings.TrimSpace(mode)) {
	case "", ColorAuto, ColorAlways, ColorNever:
		return nil
	default:
		return clierr.New(clierr.Usage, fmt.Sprintf("invalid --color value %q", mode), "use auto, always, or never")
	}
}

// ShouldColor decides whether ANSI styling should be emitted to out.
// Precedence: --color=always|never → NO_COLOR → FORCE_COLOR → TERM=dumb → TTY.
func ShouldColor(out io.Writer, mode string) bool {
	switch strings.ToLower(strings.TrimSpace(mode)) {
	case ColorAlways:
		return true
	case ColorNever:
		return false
	}
	if os.Getenv("NO_COLOR") != "" {
		return false
	}
	if os.Getenv("FORCE_COLOR") != "" {
		return true
	}
	if strings.EqualFold(os.Getenv("TERM"), "dumb") {
		return false
	}
	f, isFile := out.(*os.File)
	return isFile && isTerminal(f)
}

func isTerminal(f *os.File) bool {
	fi, err := f.Stat()
	if err != nil {
		return false
	}
	return fi.Mode()&os.ModeCharDevice != 0
}

// Writer writes formatted output to Out and human status messages to Err.
type Writer struct {
	Format    Format
	Out       io.Writer
	Err       io.Writer
	ColorMode string
	Fields    []string
}

// New creates a Writer with the resolved format writing data to out and
// status messages to os.Stderr.
func New(format Format, out io.Writer) *Writer {
	return &Writer{Format: format, Out: out, Err: os.Stderr, ColorMode: ColorAuto}
}

func (w *Writer) errWriter() io.Writer {
	if w.Err != nil {
		return w.Err
	}
	return os.Stderr
}

// WriteItems renders a typed list in the configured format. For table output,
// rowFn extracts column values from each item.
func WriteItems[T any](w *Writer, headers []string, items []T, rowFn func(T) []string) error {
	switch w.Format {
	case FormatJSON:
		return w.WriteJSON(items)
	case FormatYAML:
		return w.WriteYAML(items)
	default:
		if len(w.Fields) > 0 {
			return clierr.New(clierr.Usage, "--fields is only supported with json or yaml output", "add -o json (or -o yaml)")
		}
		rows := make([][]string, len(items))
		for i, item := range items {
			rows[i] = rowFn(item)
		}
		return w.WriteTable(headers, rows)
	}
}

// WriteDocument respects the selected serialization for arbitrary API responses.
func (w *Writer) WriteDocument(v any) error {
	if w.Format == FormatYAML {
		return w.WriteYAML(v)
	}
	return w.WriteJSON(v)
}

// WriteTable renders a columnar table with headers.
func (w *Writer) WriteTable(headers []string, rows [][]string) error {
	tw := tabwriter.NewWriter(w.Out, 0, 4, 2, ' ', 0)
	headerLine := make([]string, len(headers))
	bold := ShouldColor(w.Out, w.ColorMode)
	for i, h := range headers {
		if bold {
			headerLine[i] = "\033[1m" + h + "\033[0m"
		} else {
			headerLine[i] = h
		}
	}
	if _, err := fmt.Fprintln(tw, strings.Join(headerLine, "\t")); err != nil {
		return err
	}
	for _, row := range rows {
		if _, err := fmt.Fprintln(tw, strings.Join(row, "\t")); err != nil {
			return err
		}
	}
	return tw.Flush()
}

// WriteJSON writes v as indented JSON, applying --fields projection if set.
func (w *Writer) WriteJSON(v any) error {
	if len(w.Fields) > 0 {
		projected, err := Project(v, w.Fields)
		if err != nil {
			return err
		}
		v = projected
	}
	enc := json.NewEncoder(w.Out)
	enc.SetIndent("", "  ")
	return enc.Encode(v)
}

// WriteYAML writes v as YAML, applying --fields projection if set.
func (w *Writer) WriteYAML(v any) error {
	if len(w.Fields) > 0 {
		projected, err := Project(v, w.Fields)
		if err != nil {
			return err
		}
		v = projected
	}
	// Apply the wire names and omitempty rules used by JSON, including nested page metadata.
	raw, err := json.Marshal(v)
	if err != nil {
		return err
	}
	var normalized any
	if err := yaml.Unmarshal(raw, &normalized); err != nil {
		return err
	}
	return yaml.NewEncoder(w.Out).Encode(normalized)
}

// Success emits one result in the selected output format.
func (w *Writer) Success(result any, format string, args ...any) error {
	if w.Format == FormatJSON || w.Format == FormatYAML {
		return w.WriteDocument(result)
	}
	w.Msg(format, args...)
	return nil
}

// Msg prints a non-data status message to stderr. It is suppressed in
// structured output modes (JSON/YAML) to keep automation quiet.
func (w *Writer) Msg(format string, args ...any) {
	if w.Format == FormatJSON || w.Format == FormatYAML {
		return
	}
	_, _ = fmt.Fprintf(w.errWriter(), format+"\n", args...)
}

// Project filters v to the requested comma-separated/dot-path JSON field names
// while preserving exact numeric precision via json.Decoder.UseNumber.
func Project(v any, fields []string) (any, error) {
	clean := make([]string, 0, len(fields))
	for _, f := range fields {
		f = strings.TrimSpace(f)
		if f == "" {
			return nil, clierr.New(clierr.Usage, "empty field name in --fields", "pass comma-separated names such as --fields id,name")
		}
		for _, seg := range strings.Split(f, ".") {
			if seg == "" {
				return nil, clierr.New(clierr.Usage, fmt.Sprintf("invalid field path %q in --fields", f), "use dot paths without empty segments, e.g. span.id")
			}
		}
		clean = append(clean, f)
	}

	raw, err := json.Marshal(v)
	if err != nil {
		return nil, err
	}
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.UseNumber()
	var normalized any
	if err := dec.Decode(&normalized); err != nil {
		return nil, err
	}

	switch val := normalized.(type) {
	case []any:
		return projectSlice(val, clean)
	case map[string]any:
		if items, ok := val["results"].([]any); ok {
			projected, err := projectSlice(items, clean)
			if err != nil {
				return nil, err
			}
			out := make(map[string]any, len(val))
			for k, item := range val {
				out[k] = item
			}
			out["results"] = projected
			return out, nil
		}
		return projectMap(val, clean)
	default:
		return normalized, nil
	}
}

func projectSlice(items []any, fields []string) ([]any, error) {
	out := make([]any, len(items))
	for i, item := range items {
		m, ok := item.(map[string]any)
		if !ok {
			out[i] = item
			continue
		}
		p, err := projectMap(m, fields)
		if err != nil {
			return nil, err
		}
		out[i] = p
	}
	return out, nil
}

func projectMap(m map[string]any, fields []string) (map[string]any, error) {
	out := make(map[string]any, len(fields))
	for _, f := range fields {
		if val, ok := lookupPath(m, strings.Split(f, ".")); ok {
			out[f] = val
		}
	}
	if len(out) == 0 && len(m) > 0 {
		keys := make([]string, 0, len(m))
		for k := range m {
			keys = append(keys, k)
		}
		sort.Strings(keys)
		return nil, clierr.New(
			clierr.Usage,
			fmt.Sprintf("none of --fields %v matched response keys", fields),
			"available keys: "+strings.Join(keys, ", "),
		)
	}
	return out, nil
}

func lookupPath(m map[string]any, segs []string) (any, bool) {
	var cur any = m
	for _, seg := range segs {
		obj, ok := cur.(map[string]any)
		if !ok {
			return nil, false
		}
		next, exists := obj[seg]
		if !exists {
			return nil, false
		}
		cur = next
	}
	return cur, true
}
