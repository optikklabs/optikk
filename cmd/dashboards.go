package cmd

import (
	"encoding/json"
	"fmt"
	"net/url"
	"os"
	"regexp"
	"strings"
	"time"

	"github.com/optikklabs/optikk/v2/internal/clierr"
	"github.com/optikklabs/optikk/v2/internal/endpoint"
	"github.com/optikklabs/optikk/v2/internal/queryclient"
	"github.com/spf13/cobra"
)

func newDashboardsCmd(app *App) *cobra.Command {
	cmd := &cobra.Command{
		Use:     "dashboards",
		Aliases: []string{"dash"},
		Short:   "Manage dashboards",
		Long:    "CRUD operations for dashboard pages — list, get, create, update, delete, export, import.",
	}
	cmd.AddCommand(
		newDashboardsListCmd(app),
		newDashboardsGetCmd(app),
		newDashboardsCreateCmd(app),
		newDashboardsUpdateCmd(app),
		newDashboardsDeleteCmd(app),
		newDashboardsExportCmd(app),
		newDashboardsImportCmd(app),
		newDashboardsURLCmd(),
		newDashboardWidgetsCmd(app),
	)
	return cmd
}

func newDashboardsListCmd(app *App) *cobra.Command {
	var search, tag, cursor string
	var limit int
	var favorite bool

	cmd := &cobra.Command{
		Use:   "list",
		Short: "List dashboard pages",
		RunE: func(cmd *cobra.Command, _ []string) error {
			client, err := resolveClient(cmd, app)
			if err != nil {
				return err
			}
			defer func() { _ = client.Close() }()
			out := resolveOutput(cmd, app)

			pages, err := client.ListDashboards(cmd.Context(), search, tag, favorite, limit, cursor)
			if err != nil {
				return err
			}

			headers := []string{"ID", "NAME", "TAGS", "UPDATED"}
			return writePage(out, headers, pages, func(p queryclient.DashboardPage) []string {
				updated := "—"
				if p.UpdatedAtMs != nil {
					updated = time.UnixMilli(*p.UpdatedAtMs).UTC().Format("2006-01-02 15:04")
				}
				return []string{
					fmt.Sprintf("%d", p.ID),
					p.Name,
					fmt.Sprintf("%v", p.Tags),
					updated,
				}
			})
		},
	}

	cmd.Flags().StringVar(&search, "search", "", "filter by name")
	cmd.Flags().StringVar(&tag, "tag", "", "filter by tag")
	cmd.Flags().BoolVar(&favorite, "favorite", false, "show favorite pages only")
	cmd.Flags().IntVar(&limit, "limit", 50, "max results")
	cmd.Flags().StringVar(&cursor, "cursor", "", "pagination cursor from previous response")
	return cmd
}

func newDashboardsGetCmd(app *App) *cobra.Command {
	return &cobra.Command{
		Use:   "get <id>",
		Short: "Get dashboard page details",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			client, err := resolveClient(cmd, app)
			if err != nil {
				return err
			}
			defer func() { _ = client.Close() }()
			out := resolveOutput(cmd, app)
			id, err := parsePositiveID(args[0])
			if err != nil {
				return err
			}
			page, err := client.GetDashboard(cmd.Context(), id)
			if err != nil {
				return err
			}
			return out.WriteDocument(page)
		},
	}
}

func newDashboardsCreateCmd(app *App) *cobra.Command {
	var name, description, icon, iconColor string
	var tags []string
	var favorite, isDryRun bool

	cmd := &cobra.Command{
		Use:     "create",
		Short:   "Create a new dashboard page",
		Example: `  optikk dashboards create --name "API Overview" --tags api,production`,
		RunE: func(cmd *cobra.Command, _ []string) error {
			req := queryclient.CreatePageRequest{
				Name:        name,
				Description: description,
				Icon:        icon,
				IconColor:   iconColor,
				Tags:        tags,
				IsFavorite:  favorite,
			}
			if isDryRun {
				return dryRun(cmd, app, "DashboardsService.CreatePage", req)
			}
			client, err := resolveClient(cmd, app)
			if err != nil {
				return err
			}
			defer func() { _ = client.Close() }()
			out := resolveOutput(cmd, app)
			page, err := client.CreateDashboard(cmd.Context(), req)
			if err != nil {
				return err
			}
			return out.Success(page, "✓ Created dashboard %d: %s", page.ID, page.Name)
		},
	}

	cmd.Flags().StringVar(&name, "name", "", "dashboard name (required)")
	cmd.Flags().StringVar(&description, "description", "", "dashboard description")
	cmd.Flags().StringVar(&icon, "icon", "", "dashboard icon")
	cmd.Flags().StringVar(&iconColor, "icon-color", "", "dashboard icon color")
	cmd.Flags().StringSliceVar(&tags, "tags", nil, "dashboard tags")
	cmd.Flags().BoolVar(&favorite, "favorite", false, "mark as favorite")
	cmd.Flags().BoolVar(&isDryRun, "dry-run", false, "print the planned request without sending it")
	_ = cmd.MarkFlagRequired("name")
	return cmd
}

func newDashboardsUpdateCmd(app *App) *cobra.Command {
	var name, description, icon, iconColor string
	var tags []string
	var favorite, isDryRun bool

	cmd := &cobra.Command{
		Use:   "update <id>",
		Short: "Update a dashboard page",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			id, err := parsePositiveID(args[0])
			if err != nil {
				return err
			}
			req := queryclient.UpdatePageRequest{}
			flags := cmd.Flags()
			if flags.Changed("name") {
				req.Name = &name
			}
			if flags.Changed("description") {
				req.Description = &description
			}
			if flags.Changed("icon") {
				req.Icon = &icon
			}
			if flags.Changed("icon-color") {
				req.IconColor = &iconColor
			}
			if flags.Changed("tags") {
				req.Tags = &tags
			}
			if flags.Changed("favorite") {
				req.IsFavorite = &favorite
			}
			if req == (queryclient.UpdatePageRequest{}) {
				return clierr.New(clierr.Usage, "provide a field to update", "use --name, --description, --icon, --icon-color, --tags or --favorite")
			}
			if isDryRun {
				return dryRun(cmd, app, "DashboardsService.UpdatePage", req)
			}
			client, err := resolveClient(cmd, app)
			if err != nil {
				return err
			}
			defer func() { _ = client.Close() }()
			out := resolveOutput(cmd, app)
			page, err := client.UpdateDashboard(cmd.Context(), id, req)
			if err != nil {
				return err
			}
			return out.Success(page, "✓ Updated dashboard %d", page.ID)
		},
	}

	cmd.Flags().StringVar(&name, "name", "", "new name")
	cmd.Flags().StringVar(&description, "description", "", "new description")
	cmd.Flags().StringVar(&icon, "icon", "", "new icon")
	cmd.Flags().StringVar(&iconColor, "icon-color", "", "new icon color")
	cmd.Flags().StringSliceVar(&tags, "tags", nil, "new tags")
	cmd.Flags().BoolVar(&favorite, "favorite", false, "mark as favorite")
	cmd.Flags().BoolVar(&isDryRun, "dry-run", false, "print the planned request without sending it")
	return cmd
}

func newDashboardsDeleteCmd(app *App) *cobra.Command {
	var yes, isDryRun bool

	cmd := &cobra.Command{
		Use:   "delete <id>",
		Short: "Delete a dashboard page",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			id, err := parsePositiveID(args[0])
			if err != nil {
				return err
			}
			if isDryRun {
				return dryRun(cmd, app, "DashboardsService.DeletePage", map[string]any{"id": id})
			}
			if err := requireConfirmation(yes, fmt.Sprintf("dashboard %d", id)); err != nil {
				return err
			}
			client, err := resolveClient(cmd, app)
			if err != nil {
				return err
			}
			defer func() { _ = client.Close() }()
			out := resolveOutput(cmd, app)
			if err := client.DeleteDashboard(cmd.Context(), id); err != nil {
				return err
			}
			return out.Success(map[string]any{"id": id, "action": "deleted"}, "✓ Deleted dashboard %d", id)
		},
	}

	cmd.Flags().BoolVar(&yes, "yes", false, "confirm deletion")
	cmd.Flags().BoolVar(&isDryRun, "dry-run", false, "print the planned delete without sending it")
	return cmd
}

func newDashboardsExportCmd(app *App) *cobra.Command {
	var outputFile string

	cmd := &cobra.Command{
		Use:     "export <id>",
		Short:   "Export a dashboard as JSON",
		Args:    cobra.ExactArgs(1),
		Example: `  optikk dashboards export 3 -f dashboard.json`,
		RunE: func(cmd *cobra.Command, args []string) error {
			client, err := resolveClient(cmd, app)
			if err != nil {
				return err
			}
			defer func() { _ = client.Close() }()
			id, err := parsePositiveID(args[0])
			if err != nil {
				return err
			}
			export, err := client.ExportDashboard(cmd.Context(), id)
			if err != nil {
				return err
			}
			data, err := json.MarshalIndent(export, "", "  ")
			if err != nil {
				return err
			}
			if outputFile != "" {
				if err := os.WriteFile(outputFile, data, 0o644); err != nil {
					return err
				}
				_, err = fmt.Fprintf(cmd.ErrOrStderr(), "✓ Exported dashboard %d to %s\n", id, outputFile)
				return err
			}
			_, err = cmd.OutOrStdout().Write(append(data, '\n'))
			return err
		},
	}

	cmd.Flags().StringVarP(&outputFile, "output-file", "f", "", "write to file instead of stdout")
	return cmd
}

func newDashboardsImportCmd(app *App) *cobra.Command {
	var file, name string
	var isDryRun bool

	cmd := &cobra.Command{
		Use:     "import",
		Short:   "Import a dashboard from JSON",
		Example: `  optikk dashboards import -f dashboard.json --name "API Overview Copy"`,
		RunE: func(cmd *cobra.Command, _ []string) error {
			data, err := os.ReadFile(file)
			if err != nil {
				return fmt.Errorf("reading import file: %w", err)
			}
			var export queryclient.DashboardExport
			if err := json.Unmarshal(data, &export); err != nil {
				return fmt.Errorf("parsing import file: %w", err)
			}
			if strings.TrimSpace(export.Page.Name) == "" || export.Widgets == nil {
				return clierr.New(clierr.Usage, "invalid dashboard export", "expected page.name and a widgets array in the import file")
			}
			req := export.ImportRequest(name)
			if strings.TrimSpace(req.Name) == "" {
				return clierr.New(clierr.Usage, "empty dashboard name", "provide a non-blank --name")
			}
			for _, widget := range req.Widgets {
				if len(widget.Spec) == 0 {
					return clierr.New(clierr.Usage, "missing widget spec", "check the dashboard export")
				}
			}
			if isDryRun {
				return dryRun(cmd, app, "DashboardsService.CreatePage", req)
			}
			client, err := resolveClient(cmd, app)
			if err != nil {
				return err
			}
			defer func() { _ = client.Close() }()
			out := resolveOutput(cmd, app)
			page, err := client.CreateDashboard(cmd.Context(), req)
			if err != nil {
				return err
			}
			return out.Success(page, "✓ Imported dashboard %d: %s", page.ID, page.Name)
		},
	}

	cmd.Flags().StringVarP(&file, "file", "f", "", "JSON file to import (required)")
	cmd.Flags().StringVar(&name, "name", "", "override dashboard name")
	cmd.Flags().BoolVar(&isDryRun, "dry-run", false, "parse the file and print the planned request without sending it")
	_ = cmd.MarkFlagRequired("file")
	return cmd
}

func newDashboardsURLCmd() *cobra.Command {
	var from string

	cmd := &cobra.Command{
		Use:     "url <id>",
		Short:   "Print the web UI URL for a dashboard",
		Args:    cobra.ExactArgs(1),
		Example: `  optikk dashboards url 3 --from 1h`,
		RunE: func(cmd *cobra.Command, args []string) error {
			// Dashboards are rendered by the web app, not the API host.
			id, err := parsePositiveID(args[0])
			if err != nil {
				return err
			}
			link, err := url.Parse(fmt.Sprintf("%s/dashboards/%d", endpoint.AppURL, id))
			if err != nil {
				return err
			}
			if from != "" {
				duration := strings.TrimPrefix(from, "now-")
				if !regexp.MustCompile(`^[1-9][0-9]*[mhd]$`).MatchString(duration) {
					return clierr.New(clierr.Usage, "invalid --from", "use a duration like 15m, 1h or 7d")
				}
				link.RawQuery = url.Values{"from": {"now-" + duration}, "to": {"now"}}.Encode()
			}
			_, err = fmt.Fprintln(cmd.OutOrStdout(), link.String())
			return err
		},
	}

	cmd.Flags().StringVar(&from, "from", "", "time range to embed in URL")
	return cmd
}
