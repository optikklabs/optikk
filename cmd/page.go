package cmd

import (
	"github.com/optikklabs/optikk/v2/internal/output"
	"github.com/optikklabs/optikk/v2/internal/queryclient"
)

func writePage[T any](out *output.Writer, headers []string, page *queryclient.Page[T], row func(T) []string) error {
	switch out.Format {
	case output.FormatJSON:
		return out.WriteDocument(page)
	case output.FormatYAML:
		return out.WriteYAML(page)
	}
	if err := output.WriteItems(out, headers, page.Results, row); err != nil {
		return err
	}
	if page.PageInfo.HasMore {
		out.Msg("Next page: --cursor %s", page.PageInfo.NextCursor)
	}
	return nil
}
