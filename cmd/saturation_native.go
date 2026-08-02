package cmd

import (
	"fmt"
	"net/url"
	"regexp"
	"strconv"

	"github.com/spf13/cobra"
)

var databaseQueryHash = regexp.MustCompile(`^[0-9a-f]{16}$`)

func newSaturationNativeCommands(app *App) []*cobra.Command {
	return []*cobra.Command{
		newDatabaseQueriesCmd(app),
		newDatabaseCatalogueCmd(app),
		newDatabaseSeriesCmd(app),
		newDatabaseDetailCmd(app, "db-query-summary <hash>", "Show database query summary", "summary", false),
		newDatabaseDetailCmd(app, "db-query-timeseries <hash>", "Show database query timeseries", "timeseries", false),
		newDatabaseDetailCmd(app, "db-query-executions <hash>", "List database query executions", "executions", true),
		newSaturationRangeGetCmd(app, "kafka-clients", "List Kafka clients", "/v1/saturation/kafka/clients"),
	}
}

type databaseFilters struct {
	dbSystem, collection, server, namespace string
}

func (f *databaseFilters) addFlags(cmd *cobra.Command) {
	cmd.Flags().StringVar(&f.dbSystem, "db-system", "", "database system filter")
	cmd.Flags().StringVar(&f.collection, "collection", "", "collection or table filter")
	cmd.Flags().StringVar(&f.server, "server", "", "database server filter")
	cmd.Flags().StringVar(&f.namespace, "namespace", "", "database namespace filter")
}

func (f databaseFilters) addValues(values url.Values) {
	if f.dbSystem != "" {
		values.Set("dbSystem", f.dbSystem)
	}
	if f.collection != "" {
		values.Set("collection", f.collection)
	}
	if f.server != "" {
		values.Set("server", f.server)
	}
	if f.namespace != "" {
		values.Set("namespace", f.namespace)
	}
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
		body := map[string]any{"startTime": startMs, "endTime": endMs, "limit": limit}
		if cursor != "" {
			body["cursor"] = cursor
		}
		if queryText != "" {
			body["queryText"] = queryText
		}
		if len(dbSystems) > 0 {
			body["dbSystems"] = dbSystems
		}
		if len(collections) > 0 {
			body["collections"] = collections
		}
		if len(services) > 0 {
			body["services"] = services
		}
		for _, pair := range []struct {
			name string
			key  string
		}{
			{"min-calls", "minCallCount"}, {"max-calls", "maxCallCount"},
			{"min-errors", "minErrorCount"}, {"max-errors", "maxErrorCount"},
			{"min-p50-ms", "minP50Ms"}, {"max-p50-ms", "maxP50Ms"},
			{"min-p95-ms", "minP95Ms"}, {"max-p95-ms", "maxP95Ms"},
			{"min-p99-ms", "minP99Ms"}, {"max-p99-ms", "maxP99Ms"},
		} {
			if cmd.Flags().Changed(pair.name) {
				value, _ := cmd.Flags().GetFloat64(pair.name)
				body[pair.key] = value
			}
		}
		result, err := client.PostJSON(cmd.Context(), "/v1/database/queries/query", body)
		if err != nil {
			return err
		}
		return out.WriteJSON(result)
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
		params := rangeValues(startMs, endMs)
		params.Set("dbSystem", dbSystem)
		result, err := client.GetJSON(cmd.Context(), "/v1/saturation/database/query-performance/catalogue", params)
		if err != nil {
			return err
		}
		return out.WriteJSON(result)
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
			return fmt.Errorf("exactly one of --collection or --query-hash is required")
		}
		if queryHash != "" && !databaseQueryHash.MatchString(queryHash) {
			return fmt.Errorf("--query-hash must be 16 lowercase hexadecimal characters")
		}
		client, out, startMs, endMs, err := setupRange(cmd, app, from, to)
		if err != nil {
			return err
		}
		params := rangeValues(startMs, endMs)
		params.Set("dbSystem", dbSystem)
		params.Set("limit", strconv.Itoa(limit))
		if collection != "" {
			params.Set("collection", collection)
		} else {
			params.Set("queryHash", queryHash)
		}
		result, err := client.GetJSON(cmd.Context(), "/v1/saturation/database/query-performance/series", params)
		if err != nil {
			return err
		}
		return out.WriteJSON(result)
	}}
	addRangeFlags(cmd, &from, &to)
	cmd.Flags().StringVar(&dbSystem, "db-system", "", "database system (required)")
	cmd.Flags().StringVar(&collection, "collection", "", "collection or table")
	cmd.Flags().StringVar(&queryHash, "query-hash", "", "16-character query hash")
	cmd.Flags().IntVar(&limit, "limit", 10, "max series")
	_ = cmd.MarkFlagRequired("db-system")
	return cmd
}

func newDatabaseDetailCmd(app *App, use, short, suffix string, withLimit bool) *cobra.Command {
	var from, to string
	var filters databaseFilters
	var limit int
	cmd := &cobra.Command{Use: use, Short: short, Args: cobra.ExactArgs(1), RunE: func(cmd *cobra.Command, args []string) error {
		if !databaseQueryHash.MatchString(args[0]) {
			return fmt.Errorf("hash must be 16 lowercase hexadecimal characters")
		}
		client, out, startMs, endMs, err := setupRange(cmd, app, from, to)
		if err != nil {
			return err
		}
		params := rangeValues(startMs, endMs)
		params.Set("hash", args[0])
		filters.addValues(params)
		if withLimit {
			params.Set("limit", strconv.Itoa(limit))
		}
		result, err := client.GetJSON(cmd.Context(), "/v1/saturation/database/query-detail/"+suffix, params)
		if err != nil {
			return err
		}
		return out.WriteJSON(result)
	}}
	addRangeFlags(cmd, &from, &to)
	filters.addFlags(cmd)
	if withLimit {
		cmd.Flags().IntVar(&limit, "limit", 50, "max executions")
	}
	return cmd
}

func newSaturationRangeGetCmd(app *App, use, short, path string) *cobra.Command {
	var from, to string
	cmd := &cobra.Command{Use: use, Short: short, Args: cobra.NoArgs, RunE: func(cmd *cobra.Command, _ []string) error {
		client, out, startMs, endMs, err := setupRange(cmd, app, from, to)
		if err != nil {
			return err
		}
		result, err := client.GetJSON(cmd.Context(), path, rangeValues(startMs, endMs))
		if err != nil {
			return err
		}
		return out.WriteJSON(result)
	}}
	addRangeFlags(cmd, &from, &to)
	return cmd
}

func newSaturationFilteredCmd(app *App, use, short, path string) *cobra.Command {
	var from, to string
	var filters databaseFilters
	cmd := &cobra.Command{Use: use, Short: short, Args: cobra.NoArgs, RunE: func(cmd *cobra.Command, _ []string) error {
		client, out, startMs, endMs, err := setupRange(cmd, app, from, to)
		if err != nil {
			return err
		}
		params := rangeValues(startMs, endMs)
		filters.addValues(params)
		result, err := client.GetJSON(cmd.Context(), path, params)
		if err != nil {
			return err
		}
		return out.WriteJSON(result)
	}}
	addRangeFlags(cmd, &from, &to)
	filters.addFlags(cmd)
	return cmd
}

func newKafkaReadCmd(app *App, use, short, path, filterName string) *cobra.Command {
	var from, to, filter string
	cmd := &cobra.Command{Use: use, Short: short, Args: cobra.NoArgs, RunE: func(cmd *cobra.Command, _ []string) error {
		client, out, startMs, endMs, err := setupRange(cmd, app, from, to)
		if err != nil {
			return err
		}
		params := rangeValues(startMs, endMs)
		if filter != "" {
			params.Set(filterName, filter)
		}
		result, err := client.GetJSON(cmd.Context(), path, params)
		if err != nil {
			return err
		}
		return out.WriteJSON(result)
	}}
	addRangeFlags(cmd, &from, &to)
	cmd.Flags().StringVar(&filter, filterName, "", filterName+" filter")
	return cmd
}
