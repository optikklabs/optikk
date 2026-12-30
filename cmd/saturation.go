package cmd

import (
	"fmt"
	"regexp"

	"github.com/optikklabs/optikk/v2/internal/clierr"
	"github.com/optikklabs/optikk/v2/internal/output"
	"github.com/optikklabs/optikk/v2/internal/queryclient"
	"github.com/spf13/cobra"
)

func newSaturationCmd(app *App) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "saturation",
		Short: "Inspect database and Kafka saturation",
		Long:  "Query datastore and Kafka throughput, latency, and lag.",
	}
	cmd.AddCommand(
		newSaturationDBSystemsCmd(app),
		newSaturationDBLatencyCmd(app),
		newKafkaTopologyCmd(app),
		newKafkaTopicCmd(app),
		newKafkaGroupCmd(app),
		newDatabaseQueriesCmd(app),
		newDatabaseCatalogueCmd(app),
		newDatabaseSeriesCmd(app),
		newDatabaseDetailCmd(app, "db-query-summary <hash>", "Show database query summary", "summary", false),
		newDatabaseDetailCmd(app, "db-query-timeseries <hash>", "Show database query timeseries", "timeseries", false),
		newDatabaseDetailCmd(app, "db-query-executions <hash>", "List database query executions", "executions", true),
		newKafkaClientsCmd(app),
	)
	return cmd
}

func newSaturationDBSystemsCmd(app *App) *cobra.Command {
	var from, to string
	cmd := &cobra.Command{
		Use:     "db-systems",
		Short:   "List per-system database saturation summaries",
		Example: `  optikk saturation db-systems --from 1h`,
		RunE: func(cmd *cobra.Command, _ []string) error {
			client, out, startMs, endMs, err := setupRange(cmd, app, from, to)
			if err != nil {
				return err
			}
			defer func() { _ = client.Close() }()
			rows, err := client.ListDatastoreSystems(cmd.Context(), startMs, endMs)
			if err != nil {
				return err
			}
			headers := []string{"SYSTEM", "CATEGORY", "QUERIES", "AVG ms", "P95 ms", "ERR%", "CONNS"}
			return output.WriteItems(out, headers, rows, func(s queryclient.DatastoreSystem) []string {
				return []string{
					s.System,
					s.Category,
					fmt.Sprintf("%d", s.QueryCount),
					fmt.Sprintf("%.1f", s.AvgMs),
					fmt.Sprintf("%.1f", s.P95Ms),
					formatOptional("%.2f", s.ErrorRate),
					fmt.Sprintf("%d", s.ActiveConnections),
				}
			})
		},
	}
	addRangeFlags(cmd, &from, &to)
	return cmd
}

var databaseQueryHash = regexp.MustCompile(`^[0-9a-f]{16}$`)

type databaseFilters struct {
	dbSystem, collection string
}

func (f *databaseFilters) addFlags(cmd *cobra.Command) {
	cmd.Flags().StringVar(&f.dbSystem, "db-system", "", "database system filter")
	cmd.Flags().StringVar(&f.collection, "collection", "", "collection or table filter")
}

func newSaturationDBLatencyCmd(app *App) *cobra.Command {
	var from, to string
	var filters databaseFilters
	cmd := &cobra.Command{Use: "db-latency", Short: "Show database latency by system", Args: cobra.NoArgs, RunE: func(cmd *cobra.Command, _ []string) error {
		client, out, startMs, endMs, err := setupRange(cmd, app, from, to)
		if err != nil {
			return err
		}
		defer func() { _ = client.Close() }()
		result, err := client.DBLatencyBySystem(cmd.Context(), startMs, endMs, filters.collection, filters.dbSystem)
		if err != nil {
			return err
		}
		return out.WriteDocument(result)
	}}
	addRangeFlags(cmd, &from, &to)
	filters.addFlags(cmd)
	return cmd
}

func newDatabaseQueriesCmd(app *App) *cobra.Command {
	var from, to, cursor, queryText string
	var limit int
	var dbSystems, collections, services []string
	cmd := &cobra.Command{Use: "db-queries", Short: "Search aggregated database query patterns", Args: cobra.NoArgs, RunE: func(cmd *cobra.Command, _ []string) error {
		client, out, startMs, endMs, err := setupRange(cmd, app, from, to)
		if err != nil {
			return err
		}
		defer func() { _ = client.Close() }()
		req := queryclient.DBQueriesRequest{
			StartMs: startMs, EndMs: endMs, Limit: limit, Cursor: cursor,
			QueryText: queryText, DBSystems: dbSystems, Collections: collections, Services: services,
		}
		if cmd.Flags().Changed("min-calls") {
			v, _ := cmd.Flags().GetFloat64("min-calls")
			u := uint64(v)
			req.MinCallCount = &u
		}
		if cmd.Flags().Changed("max-calls") {
			v, _ := cmd.Flags().GetFloat64("max-calls")
			u := uint64(v)
			req.MaxCallCount = &u
		}
		if cmd.Flags().Changed("min-errors") {
			v, _ := cmd.Flags().GetFloat64("min-errors")
			u := uint64(v)
			req.MinErrorCount = &u
		}
		if cmd.Flags().Changed("max-errors") {
			v, _ := cmd.Flags().GetFloat64("max-errors")
			u := uint64(v)
			req.MaxErrorCount = &u
		}
		if cmd.Flags().Changed("min-p50-ms") {
			v, _ := cmd.Flags().GetFloat64("min-p50-ms")
			req.MinP50Ms = &v
		}
		if cmd.Flags().Changed("max-p50-ms") {
			v, _ := cmd.Flags().GetFloat64("max-p50-ms")
			req.MaxP50Ms = &v
		}
		if cmd.Flags().Changed("min-p95-ms") {
			v, _ := cmd.Flags().GetFloat64("min-p95-ms")
			req.MinP95Ms = &v
		}
		if cmd.Flags().Changed("max-p95-ms") {
			v, _ := cmd.Flags().GetFloat64("max-p95-ms")
			req.MaxP95Ms = &v
		}
		if cmd.Flags().Changed("min-p99-ms") {
			v, _ := cmd.Flags().GetFloat64("min-p99-ms")
			req.MinP99Ms = &v
		}
		if cmd.Flags().Changed("max-p99-ms") {
			v, _ := cmd.Flags().GetFloat64("max-p99-ms")
			req.MaxP99Ms = &v
		}
		result, err := client.QueryDBQueries(cmd.Context(), req)
		if err != nil {
			return err
		}
		return out.WriteDocument(result)
	}}
	addRangeFlags(cmd, &from, &to)
	cmd.Flags().IntVar(&limit, "limit", 100, "max results")
	cmd.Flags().StringVar(&cursor, "cursor", "", "pagination cursor")
	cmd.Flags().StringVarP(&queryText, "query", "q", "", "search query text")
	cmd.Flags().StringSliceVar(&dbSystems, "db-system", nil, "database systems")
	cmd.Flags().StringSliceVar(&collections, "collection", nil, "collections or tables")
	cmd.Flags().StringSliceVar(&services, "service", nil, "calling services")
	for _, name := range []string{"min-calls", "max-calls", "min-errors", "max-errors", "min-p50-ms", "max-p50-ms", "min-p95-ms", "max-p95-ms", "min-p99-ms", "max-p99-ms"} {
		cmd.Flags().Float64(name, 0, "numeric query filter")
	}
	return cmd
}

func newDatabaseCatalogueCmd(app *App) *cobra.Command {
	var from, to, dbSystem string
	cmd := &cobra.Command{Use: "db-query-catalogue", Short: "List database collections and query patterns", Args: cobra.NoArgs, RunE: func(cmd *cobra.Command, _ []string) error {
		client, out, startMs, endMs, err := setupRange(cmd, app, from, to)
		if err != nil {
			return err
		}
		defer func() { _ = client.Close() }()
		result, err := client.DBQueryCatalogue(cmd.Context(), startMs, endMs, dbSystem)
		if err != nil {
			return err
		}
		return out.WriteDocument(result)
	}}
	addRangeFlags(cmd, &from, &to)
	cmd.Flags().StringVar(&dbSystem, "db-system", "", "database system (required)")
	_ = cmd.MarkFlagRequired("db-system")
	return cmd
}

func newDatabaseSeriesCmd(app *App) *cobra.Command {
	var from, to, dbSystem, collection, queryHash string
	var limit int
	cmd := &cobra.Command{Use: "db-query-series", Short: "Compare database query latency series", Args: cobra.NoArgs, RunE: func(cmd *cobra.Command, _ []string) error {
		if (collection == "") == (queryHash == "") {
			return clierr.New(clierr.Usage, "exactly one of --collection or --query-hash is required", "run: optikk saturation db-query-series --help")
		}
		if queryHash != "" && !databaseQueryHash.MatchString(queryHash) {
			return clierr.New(clierr.Usage, "--query-hash must be 16 lowercase hexadecimal characters", "")
		}
		client, out, startMs, endMs, err := setupRange(cmd, app, from, to)
		if err != nil {
			return err
		}
		defer func() { _ = client.Close() }()
		result, err := client.DBQuerySeries(cmd.Context(), startMs, endMs, dbSystem, collection, queryHash, limit)
		if err != nil {
			return err
		}
		return out.WriteDocument(result)
	}}
	addRangeFlags(cmd, &from, &to)
	cmd.Flags().StringVar(&dbSystem, "db-system", "", "database system (required)")
	cmd.Flags().StringVar(&collection, "collection", "", "collection or table")
	cmd.Flags().StringVar(&queryHash, "query-hash", "", "16-character query hash")
	cmd.Flags().IntVar(&limit, "limit", 10, "max series")
	_ = cmd.MarkFlagRequired("db-system")
	return cmd
}

func newDatabaseDetailCmd(app *App, use, short, kind string, withLimit bool) *cobra.Command {
	var from, to string
	var filters databaseFilters
	var limit int
	cmd := &cobra.Command{Use: use, Short: short, Args: cobra.ExactArgs(1), RunE: func(cmd *cobra.Command, args []string) error {
		if !databaseQueryHash.MatchString(args[0]) {
			return clierr.New(clierr.Usage, "hash must be 16 lowercase hexadecimal characters", "")
		}
		client, out, startMs, endMs, err := setupRange(cmd, app, from, to)
		if err != nil {
			return err
		}
		defer func() { _ = client.Close() }()
		result, err := client.DBQueryDetail(cmd.Context(), kind, startMs, endMs, args[0], filters.collection, filters.dbSystem, limit)
		if err != nil {
			return err
		}
		return out.WriteDocument(result)
	}}
	addRangeFlags(cmd, &from, &to)
	filters.addFlags(cmd)
	if withLimit {
		cmd.Flags().IntVar(&limit, "limit", 50, "max executions")
	}
	return cmd
}

func newKafkaTopologyCmd(app *App) *cobra.Command {
	var from, to string
	var services []string
	cmd := &cobra.Command{Use: "kafka-topology", Short: "Show the Kafka producer/consumer topology", Args: cobra.NoArgs, RunE: func(cmd *cobra.Command, _ []string) error {
		client, out, startMs, endMs, err := setupRange(cmd, app, from, to)
		if err != nil {
			return err
		}
		defer func() { _ = client.Close() }()
		result, err := client.KafkaTopology(cmd.Context(), startMs, endMs, services)
		if err != nil {
			return err
		}
		return out.WriteDocument(result)
	}}
	addRangeFlags(cmd, &from, &to)
	cmd.Flags().StringSliceVar(&services, "services", nil, "services filter")
	return cmd
}

func newKafkaTopicCmd(app *App) *cobra.Command {
	var from, to, topic string
	cmd := &cobra.Command{Use: "kafka-throughput", Short: "Show per-topic Kafka throughput", Args: cobra.NoArgs, RunE: func(cmd *cobra.Command, _ []string) error {
		client, out, startMs, endMs, err := setupRange(cmd, app, from, to)
		if err != nil {
			return err
		}
		defer func() { _ = client.Close() }()
		result, err := client.KafkaTopicThroughput(cmd.Context(), startMs, endMs, topic)
		if err != nil {
			return err
		}
		return out.WriteDocument(result)
	}}
	addRangeFlags(cmd, &from, &to)
	cmd.Flags().StringVar(&topic, "topic", "", "topic filter")
	return cmd
}

func newKafkaGroupCmd(app *App) *cobra.Command {
	var from, to, group string
	cmd := &cobra.Command{Use: "kafka-groups", Short: "Show consumer-group partitions and lag", Args: cobra.NoArgs, RunE: func(cmd *cobra.Command, _ []string) error {
		client, out, startMs, endMs, err := setupRange(cmd, app, from, to)
		if err != nil {
			return err
		}
		defer func() { _ = client.Close() }()
		result, err := client.KafkaGroupPartitions(cmd.Context(), startMs, endMs, group)
		if err != nil {
			return err
		}
		return out.WriteDocument(result)
	}}
	addRangeFlags(cmd, &from, &to)
	cmd.Flags().StringVar(&group, "group", "", "group filter")
	return cmd
}

func newKafkaClientsCmd(app *App) *cobra.Command {
	var from, to string
	cmd := &cobra.Command{Use: "kafka-clients", Short: "List Kafka clients", Args: cobra.NoArgs, RunE: func(cmd *cobra.Command, _ []string) error {
		client, out, startMs, endMs, err := setupRange(cmd, app, from, to)
		if err != nil {
			return err
		}
		defer func() { _ = client.Close() }()
		result, err := client.KafkaClients(cmd.Context(), startMs, endMs)
		if err != nil {
			return err
		}
		return out.WriteDocument(result)
	}}
	addRangeFlags(cmd, &from, &to)
	return cmd
}
