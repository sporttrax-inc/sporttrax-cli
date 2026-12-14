package mcp

import (
	"context"
	"fmt"
	"net/url"
	"strconv"
	"strings"

	"github.com/google/jsonschema-go/jsonschema"
	sdk "github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/sporttrax-inc/sporttrax-cli/internal/api"
)

type listBenchmarksArgs struct {
	EventID              int64    `json:"event_id,omitempty" jsonschema:"filter by event ID"`
	BaseEventID          int64    `json:"base_event_id,omitempty" jsonschema:"filter by base event ID (standards across genders)"`
	BenchmarkSetID       int64    `json:"benchmark_set_id,omitempty" jsonschema:"filter by benchmark set ID"`
	SanctionerID         int64    `json:"sanctioner_id,omitempty" jsonschema:"filter by sanctioner ID"`
	SeasonID             int64    `json:"season_id,omitempty" jsonschema:"filter by season ID"`
	ClassificationID     int64    `json:"classification_id,omitempty" jsonschema:"filter by classification ID"`
	CompetitionYearID    int64    `json:"competition_year_id,omitempty" jsonschema:"filter by competition year ID"`
	Level                string   `json:"level,omitempty" jsonschema:"competition level filter"`
	TeamCountryStateCode string   `json:"team_country_state_code,omitempty" jsonschema:"ISO country-state code filter, e.g. US-UT"`
	Types                []string `json:"types,omitempty" jsonschema:"benchmark type filter values"`
	Limit                int      `json:"limit,omitempty" jsonschema:"maximum benchmarks to return; default 25, max 100 — keep small"`
}

type getBenchmarkArgs struct {
	ID int64 `json:"id" jsonschema:"numeric benchmark ID, as found in a result achievement's benchmark_id"`
}

func listBenchmarksSchema() (*jsonschema.Schema, error) {
	schema, err := jsonschema.For[listBenchmarksArgs](nil)
	if err != nil {
		return nil, err
	}
	schema.Properties["level"].Enum = enumOf(api.Levels...)
	if prop := schema.Properties["types"]; prop != nil && prop.Items != nil {
		prop.Items.Enum = enumOf(api.BenchmarkTypes...)
	}
	setMinimumOne(schema,
		"event_id", "base_event_id", "benchmark_set_id",
		"sanctioner_id", "season_id", "classification_id", "competition_year_id",
	)
	return schema, nil
}

func registerBenchmarkTools(s *sdk.Server, client *api.Client) {
	benchmarksSchema, err := listBenchmarksSchema()
	if err != nil {
		panic(err) // static schema construction; fails only on a programming error
	}
	getBenchmarkSchema, err := positiveIDSchema[getBenchmarkArgs]()
	if err != nil {
		panic(err) // static schema construction; fails only on a programming error
	}
	sdk.AddTool(s, &sdk.Tool{
		Name:        "list_benchmarks",
		InputSchema: benchmarksSchema,
		Annotations: readOnlyToolAnnotations(),
		Description: "List qualifying standards and benchmarks results are measured against. " +
			"Returns {data, count, has_more}: data records are (id, type, abbr, event_id, " +
			"base_event_id, mark (value, type, display, english, metric), set (id, name, " +
			"description), sanctioner, classification, season, competition_year, level, " +
			"team_type, team_country_state_code, meet_country_state_code, timing_type, " +
			"is_legal, is_official, is_exhibition). Null scope fields mean unrestricted. " +
			"Use get_benchmark to resolve a benchmark_id from a result's achievement.",
	}, func(ctx context.Context, req *sdk.CallToolRequest, args listBenchmarksArgs) (*sdk.CallToolResult, any, error) {
		for field, v := range map[string]int64{
			"event_id":            args.EventID,
			"base_event_id":       args.BaseEventID,
			"benchmark_set_id":    args.BenchmarkSetID,
			"sanctioner_id":       args.SanctionerID,
			"season_id":           args.SeasonID,
			"classification_id":   args.ClassificationID,
			"competition_year_id": args.CompetitionYearID,
		} {
			if v < 0 {
				return nil, nil, fmt.Errorf("invalid %s %d: must be a positive number", field, v)
			}
		}
		query := url.Values{}
		for param, v := range map[string]int64{
			"filter[event_id]":            args.EventID,
			"filter[base_event_id]":       args.BaseEventID,
			"filter[benchmark_set_id]":    args.BenchmarkSetID,
			"filter[sanctioner_id]":       args.SanctionerID,
			"filter[season_id]":           args.SeasonID,
			"filter[classification_id]":   args.ClassificationID,
			"filter[competition_year_id]": args.CompetitionYearID,
		} {
			if v > 0 {
				query.Set(param, strconv.FormatInt(v, 10))
			}
		}
		if args.Level != "" {
			query.Set("filter[level]", args.Level)
		}
		if args.TeamCountryStateCode != "" {
			query.Set("filter[team_country_state_code]", args.TeamCountryStateCode)
		}
		if len(args.Types) > 0 {
			query.Set("filter[type]", strings.Join(args.Types, ","))
		}
		res, err := client.List(ctx, "/benchmarks", query, boundedLimit(args.Limit))
		if err != nil {
			return nil, nil, err
		}
		return listResult(res)
	})

	sdk.AddTool(s, &sdk.Tool{
		Name:        "get_benchmark",
		InputSchema: getBenchmarkSchema,
		Annotations: readOnlyToolAnnotations(),
		Description: "Fetch one benchmark (qualifying standard) by its numeric ID. Returns the " +
			"full benchmark record as JSON, including the target mark, set, sanctioner, " +
			"classification, and scope restrictions.",
	}, func(ctx context.Context, req *sdk.CallToolRequest, args getBenchmarkArgs) (*sdk.CallToolResult, any, error) {
		if err := validateID("id", args.ID); err != nil {
			return nil, nil, err
		}
		raw, err := client.GetRaw(ctx, "/benchmarks/"+strconv.FormatInt(args.ID, 10))
		if err != nil {
			return nil, nil, err
		}
		return jsonResult(raw)
	})
}
