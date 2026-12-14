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

type listResultsArgs struct {
	MeetID          int64    `json:"meet_id,omitempty" jsonschema:"anchor: single meet ID — at least one of meet_id/meet_ids, athlete_id/athlete_ids, or team_id/team_ids is required"`
	MeetIDs         []int64  `json:"meet_ids,omitempty" jsonschema:"anchor: multiple meet IDs (max 50 total with meet_id)"`
	AthleteID       int64    `json:"athlete_id,omitempty" jsonschema:"anchor: single athlete ID"`
	AthleteIDs      []int64  `json:"athlete_ids,omitempty" jsonschema:"anchor: multiple athlete IDs (max 50 total with athlete_id)"`
	TeamID          int64    `json:"team_id,omitempty" jsonschema:"anchor: single team ID"`
	TeamIDs         []int64  `json:"team_ids,omitempty" jsonschema:"anchor: multiple team IDs (max 50 total with team_id)"`
	EventID         int64    `json:"event_id,omitempty" jsonschema:"filter by single event ID"`
	EventIDs        []int64  `json:"event_ids,omitempty" jsonschema:"filter by multiple event IDs (max 50 total with event_id)"`
	BaseEventID     int64    `json:"base_event_id,omitempty" jsonschema:"filter by single base event ID"`
	BaseEventIDs    []int64  `json:"base_event_ids,omitempty" jsonschema:"filter by multiple base event IDs (max 50 total with base_event_id)"`
	Bib             int64    `json:"bib,omitempty" jsonschema:"filter by contestant bib number (requires meet_id or meet_ids)"`
	Achievements    []string `json:"achievements,omitempty" jsonschema:"filter by achievement types earned (e.g. personal_record, tied_personal_record, met_qualifying_standard)"`
	BenchmarkID     int64    `json:"benchmark_id,omitempty" jsonschema:"filter by single benchmark ID earned"`
	BenchmarkIDs    []int64  `json:"benchmark_ids,omitempty" jsonschema:"filter by multiple benchmark IDs earned (max 50 total with benchmark_id)"`
	Gender          string   `json:"gender,omitempty" jsonschema:"gender filter"`
	Sport           string   `json:"sport,omitempty" jsonschema:"sport filter: track (track & field), xc (cross country), or road (road racing)"`
	Level           string   `json:"level,omitempty" jsonschema:"competition level filter"`
	Round           string   `json:"round,omitempty" jsonschema:"round filter"`
	Official        *bool    `json:"official,omitempty" jsonschema:"only official (true) or unofficial (false) results"`
	Relay           *bool    `json:"relay,omitempty" jsonschema:"only relay (true) or individual (false) results"`
	Valid           *bool    `json:"valid,omitempty" jsonschema:"only valid (true) or invalid (false) results"`
	InvalidStatuses []string `json:"invalid_statuses,omitempty" jsonschema:"filter by invalid status codes (dns, fs, dnf, dq, scr, nm)"`
	Mark            string   `json:"mark,omitempty" jsonschema:"exact mark comparison (requires event_id/base_event_id of one mark type)"`
	MarkLTE         string   `json:"mark_lte,omitempty" jsonschema:"mark <= value comparison (requires event_id/base_event_id of one mark type)"`
	MarkGTE         string   `json:"mark_gte,omitempty" jsonschema:"mark >= value comparison (requires event_id/base_event_id of one mark type)"`
	MarkUnit        string   `json:"mark_unit,omitempty" jsonschema:"unit system for distance mark comparisons: metric (default) or english"`
	From            string   `json:"from,omitempty" jsonschema:"only results on or after this date (YYYY-MM-DD)"`
	To              string   `json:"to,omitempty" jsonschema:"only results on or before this date (YYYY-MM-DD)"`
	Sort            string   `json:"sort,omitempty" jsonschema:"sort order; prefix - for descending (default id; mark/-mark requires an event filter)"`
	Limit           int      `json:"limit,omitempty" jsonschema:"maximum results to return; default 25, max 100 — keep small"`
}

type getResultArgs struct {
	ID int64 `json:"id" jsonschema:"numeric result ID"`
}

func enumOf(values ...string) []any {
	out := make([]any, len(values))
	for i, v := range values {
		out[i] = v
	}
	return out
}

// listResultsSchema tightens the inferred schema with the server's enum
// values so AI callers can't send silently-no-match filter values.
func listResultsSchema() (*jsonschema.Schema, error) {
	schema, err := jsonschema.For[listResultsArgs](nil)
	if err != nil {
		return nil, err
	}
	schema.Properties["gender"].Enum = enumOf(api.Genders...)
	schema.Properties["sport"].Enum = enumOf(api.Sports...)
	schema.Properties["level"].Enum = enumOf(api.Levels...)
	schema.Properties["round"].Enum = enumOf(api.Rounds...)
	schema.Properties["mark_unit"].Enum = enumOf(api.MarkUnits...)
	schema.Properties["sort"].Enum = enumOf(api.ResultSorts...)
	if prop := schema.Properties["achievements"]; prop != nil && prop.Items != nil {
		prop.Items.Enum = enumOf(api.AchievementTypes...)
	}
	if prop := schema.Properties["invalid_statuses"]; prop != nil && prop.Items != nil {
		prop.Items.Enum = enumOf(api.InvalidStatuses...)
	}
	schema.Properties["from"].Pattern = datePattern
	schema.Properties["to"].Pattern = datePattern
	setMinimumOne(schema, "meet_id", "athlete_id", "team_id", "event_id", "base_event_id", "benchmark_id", "bib")
	setIDArrayConstraints(schema, "meet_ids", "athlete_ids", "team_ids", "event_ids", "base_event_ids", "benchmark_ids")
	return schema, nil
}

func mergeIDs(field string, single int64, many []int64) ([]string, error) {
	if single < 0 {
		return nil, fmt.Errorf("invalid %s %d: must be a positive number", field, single)
	}
	out := make([]string, 0, len(many)+1)
	if single > 0 {
		out = append(out, strconv.FormatInt(single, 10))
	}
	for _, id := range many {
		if id < 1 {
			return nil, fmt.Errorf("invalid %s %d: must be a positive number", field, id)
		}
		out = append(out, strconv.FormatInt(id, 10))
	}
	if len(out) > api.MaxFilterIDs {
		return nil, fmt.Errorf("invalid %s: accepts at most %d IDs (got %d)", field, api.MaxFilterIDs, len(out))
	}
	return out, nil
}

func registerResultTools(s *sdk.Server, client *api.Client) {
	resultsSchema, err := listResultsSchema()
	if err != nil {
		panic(err) // static schema construction; fails only on a programming error
	}
	getResultSchema, err := positiveIDSchema[getResultArgs]()
	if err != nil {
		panic(err) // static schema construction; fails only on a programming error
	}
	sdk.AddTool(s, &sdk.Tool{
		Name:        "list_results",
		InputSchema: resultsSchema,
		Annotations: readOnlyToolAnnotations(),
		Description: "List competition results, requiring at least one anchor (meet_id/meet_ids, " +
			"athlete_id/athlete_ids, or team_id/team_ids; up to 50 IDs per filter). Supports " +
			"mark comparisons (mark, mark_lte, mark_gte, mark_unit) and sort=\"mark\"/\"-mark\" " +
			"(requiring event_id/base_event_id of one mark type), bib (requiring meet), " +
			"achievements, benchmark_id/benchmark_ids, valid, and invalid_statuses. Returns " +
			"{data, count, has_more}; when has_more is true the window was truncated at limit — " +
			"narrow filters or raise limit before summarizing as complete. data records: ids " +
			"(meet/athlete/team/event/base_event/relay_team), sport, gender, level, round, at " +
			"(date), timing_type, athlete (first_name, last_name, grade), team (name, abbr), " +
			"meet (name), event (name, name_with_gender), division, mark (value, type, display, " +
			"english, metric — all null for markless results), wind, is_legal, invalid_status " +
			"(DNS/FS/DNF/DQ/SCR/NM when the result has no mark), place (THE place to use: the " +
			"athlete's position within the meet event round), flight_place, flight_group_place, " +
			"points, is_official, is_valid, achievements ({type, abbr, benchmark_id}). Use " +
			"get_result for a single known ID.",
	}, func(ctx context.Context, req *sdk.CallToolRequest, args listResultsArgs) (*sdk.CallToolResult, any, error) {
		query := url.Values{}

		idGroups := []struct {
			field  string
			param  string
			single int64
			many   []int64
			anchor bool
			meet   bool
			event  bool
		}{
			{"meet_id", "filter[meet_id]", args.MeetID, args.MeetIDs, true, true, false},
			{"athlete_id", "filter[athlete_id]", args.AthleteID, args.AthleteIDs, true, false, false},
			{"team_id", "filter[team_id]", args.TeamID, args.TeamIDs, true, false, false},
			{"event_id", "filter[event_id]", args.EventID, args.EventIDs, false, false, true},
			{"base_event_id", "filter[base_event_id]", args.BaseEventID, args.BaseEventIDs, false, false, true},
			{"benchmark_id", "filter[benchmark_id]", args.BenchmarkID, args.BenchmarkIDs, false, false, false},
		}
		anchors := 0
		hasMeet := false
		hasEvent := false
		for _, g := range idGroups {
			ids, err := mergeIDs(g.field, g.single, g.many)
			if err != nil {
				return nil, nil, err
			}
			if len(ids) == 0 {
				continue
			}
			query.Set(g.param, strings.Join(ids, ","))
			if g.anchor {
				anchors++
			}
			if g.meet {
				hasMeet = true
			}
			if g.event {
				hasEvent = true
			}
		}
		if anchors == 0 {
			return nil, nil, fmt.Errorf("at least one anchor is required: meet_id/meet_ids, athlete_id/athlete_ids, or team_id/team_ids")
		}
		if args.Bib < 0 {
			return nil, nil, fmt.Errorf("invalid bib %d: must be a positive number", args.Bib)
		}
		if args.Bib > 0 {
			if !hasMeet {
				return nil, nil, fmt.Errorf("meet_id or meet_ids is required when bib is set")
			}
			query.Set("filter[bib]", strconv.FormatInt(args.Bib, 10))
		}
		for field, v := range map[string]string{"from": args.From, "to": args.To} {
			if v != "" {
				if err := validateDate(field, v); err != nil {
					return nil, nil, err
				}
			}
		}
		hasMarkFilter := args.Mark != "" || args.MarkLTE != "" || args.MarkGTE != ""
		if args.MarkUnit != "" && !hasMarkFilter {
			return nil, nil, fmt.Errorf("mark_unit requires mark, mark_lte, or mark_gte")
		}
		wantsMark := hasMarkFilter || args.Sort == "mark" || args.Sort == "-mark"
		if wantsMark && !hasEvent {
			return nil, nil, fmt.Errorf("comparing or sorting by mark requires event_id/event_ids or base_event_id/base_event_ids")
		}
		if len(args.Achievements) > 0 {
			query.Set("filter[achievement]", strings.Join(args.Achievements, ","))
		}
		if len(args.InvalidStatuses) > 0 {
			query.Set("filter[invalid_status]", strings.Join(args.InvalidStatuses, ","))
		}
		for param, v := range map[string]string{
			"filter[gender]":   args.Gender,
			"filter[sport]":    args.Sport,
			"filter[level]":    args.Level,
			"filter[round]":    args.Round,
			"filter[mark]":     args.Mark,
			"filter[mark_lte]": args.MarkLTE,
			"filter[mark_gte]": args.MarkGTE,
			"mark_unit":        args.MarkUnit,
			"filter[from]":     args.From,
			"filter[to]":       args.To,
			"sort":             args.Sort,
		} {
			if v != "" {
				query.Set(param, v)
			}
		}
		// Boolean columns filter on 1/0, not true/false strings.
		for param, v := range map[string]*bool{
			"filter[is_official]":   args.Official,
			"filter[is_relay_team]": args.Relay,
			"filter[is_valid]":      args.Valid,
		} {
			if v != nil {
				if *v {
					query.Set(param, "1")
				} else {
					query.Set(param, "0")
				}
			}
		}

		res, err := client.List(ctx, "/results", query, boundedLimit(args.Limit))
		if err != nil {
			return nil, nil, err
		}
		return listResult(res)
	})

	sdk.AddTool(s, &sdk.Tool{
		Name:        "get_result",
		InputSchema: getResultSchema,
		Annotations: readOnlyToolAnnotations(),
		Description: "Fetch one competition result by its numeric ID. Returns the full result " +
			"record as JSON, including the mark, athlete, team, and placement details.",
	}, func(ctx context.Context, req *sdk.CallToolRequest, args getResultArgs) (*sdk.CallToolResult, any, error) {
		if err := validateID("id", args.ID); err != nil {
			return nil, nil, err
		}
		raw, err := client.GetRaw(ctx, "/results/"+strconv.FormatInt(args.ID, 10))
		if err != nil {
			return nil, nil, err
		}
		return jsonResult(raw)
	})
}
