package cli

import (
	"encoding/json"
	"fmt"
	"net/url"
	"strconv"
	"strings"

	"github.com/spf13/cobra"

	"github.com/sporttrax-inc/sporttrax-cli/internal/api"
	"github.com/sporttrax-inc/sporttrax-cli/internal/ui"
)

var benchmarkCmd = &cobra.Command{
	Use:   "benchmark",
	Short: "Work with benchmarks",
	Long: `Browse qualifying standards and other benchmarks results can be
measured against.

Use a benchmark's ID with ` + "`sporttrax result list --benchmark <id>`" + ` to find
results that earned it, or resolve benchmark_id from a result's
met_qualifying_standard achievement.`,
}

var benchmarkListCmd = &cobra.Command{
	Use:   "list",
	Short: "List benchmarks",
	Example: `  sporttrax benchmark list
  sporttrax benchmark list --base-event 1 --team-country-state-code US-UT
  sporttrax benchmark list --level high_school --type qualifying_standard
  sporttrax benchmark list --limit all --csv > standards.csv`,
	Args: cobra.NoArgs,
	RunE: runBenchmarkList,
}

var benchmarkViewCmd = &cobra.Command{
	Use:   "view <id>",
	Short: "View a single benchmark",
	Example: `  sporttrax benchmark view 42
  sporttrax benchmark view 42 --json`,
	Args: cobra.ExactArgs(1),
	RunE: runBenchmarkView,
}

func init() {
	f := benchmarkListCmd.Flags()
	f.StringSlice("event", nil, "filter by event ID (comma-separated or repeated)")
	f.StringSlice("base-event", nil, "filter by base event ID (comma-separated or repeated)")
	f.StringSlice("benchmark-set", nil, "filter by benchmark set ID (comma-separated or repeated)")
	f.StringSlice("sanctioner", nil, "filter by sanctioner ID (comma-separated or repeated)")
	f.StringSlice("season", nil, "filter by season ID (comma-separated or repeated)")
	f.StringSlice("classification", nil, "filter by classification ID (comma-separated or repeated)")
	f.StringSlice("competition-year", nil, "filter by competition year ID (comma-separated or repeated)")
	f.String("level", "", "filter by level: "+strings.Join(api.Levels, ", "))
	f.String("team-country-state-code", "", "filter by ISO country-state code, e.g. US-UT")
	f.StringSlice("type", nil, "filter by benchmark type: "+strings.Join(api.BenchmarkTypes, ", "))
	f.StringP("limit", "L", "30", `maximum benchmarks to fetch, or "all"`)
	f.String("units", "",
		`unit system for displayed marks: english, metric (default: "units" in config.yaml, else the mark's native form)`)

	for flag, values := range map[string][]string{
		"level": api.Levels,
		"type":  api.BenchmarkTypes,
	} {
		_ = benchmarkListCmd.RegisterFlagCompletionFunc(flag,
			cobra.FixedCompletions(values, cobra.ShellCompDirectiveNoFileComp))
	}

	benchmarkCmd.AddCommand(benchmarkListCmd, benchmarkViewCmd)
	rootCmd.AddCommand(benchmarkCmd)
}

func runBenchmarkList(cmd *cobra.Command, args []string) error {
	env, err := environment(cmd)
	if err != nil {
		return err
	}
	token, err := requireToken(env)
	if err != nil {
		return err
	}
	limit, err := parseLimit(cmd)
	if err != nil {
		return err
	}
	units, err := displayUnits(cmd)
	if err != nil {
		return err
	}

	query := url.Values{}
	for flag, param := range map[string]string{
		"event":            "filter[event_id]",
		"base-event":       "filter[base_event_id]",
		"benchmark-set":    "filter[benchmark_set_id]",
		"sanctioner":       "filter[sanctioner_id]",
		"season":           "filter[season_id]",
		"classification":   "filter[classification_id]",
		"competition-year": "filter[competition_year_id]",
	} {
		if !cmd.Flags().Changed(flag) {
			continue
		}
		raw, _ := cmd.Flags().GetStringSlice(flag)
		ids, err := parseIDList(flag, raw)
		if err != nil {
			return err
		}
		query.Set(param, strings.Join(ids, ","))
	}

	if v, _ := cmd.Flags().GetString("level"); v != "" {
		if err := validateEnum("level", v, api.Levels); err != nil {
			return err
		}
		query.Set("filter[level]", v)
	}
	if v, _ := cmd.Flags().GetString("team-country-state-code"); v != "" {
		query.Set("filter[team_country_state_code]", v)
	}
	if cmd.Flags().Changed("type") {
		raw, _ := cmd.Flags().GetStringSlice("type")
		types, err := validateEnumList("type", raw, api.BenchmarkTypes)
		if err != nil {
			return err
		}
		query.Set("filter[type]", strings.Join(types, ","))
	}

	warnLimitAll(cmd, limit)
	res, err := newClient(cmd, env, token).List(cmd.Context(), "/benchmarks", query, limit)
	if err != nil {
		return err
	}
	items := res.Items

	out := cmd.OutOrStdout()
	if jsonOutput(cmd) {
		return ui.JSON(out, items)
	}

	tbl := ui.Table{Headers: []string{"ID", "ABBR", "SET", "EVENT ID", "MARK", "CLASSIFICATION", "SANCTIONER", "SEASON"}}
	for _, raw := range items {
		var b api.Benchmark
		if err := json.Unmarshal(raw, &b); err != nil {
			return fmt.Errorf("unexpected benchmark payload: %w", err)
		}
		tbl.Rows = append(tbl.Rows, []string{
			strconv.FormatInt(b.ID, 10),
			strPtr(b.Abbr),
			b.Set.Name,
			strconv.FormatInt(b.EventID, 10),
			markDisplayWithUnits(b.Mark, units),
			classificationName(b.Classification),
			namedRefName(b.Sanctioner),
			namedRefName(b.Season),
		})
	}
	if csvOutput(cmd) {
		return tbl.RenderCSV(out)
	}
	if len(tbl.Rows) == 0 && ui.IsTTY(out) {
		fmt.Fprintln(out, "No benchmarks found")
		return nil
	}
	if err := tbl.Render(out); err != nil {
		return err
	}
	if res.HasMore {
		ui.Note(out, fmt.Sprintf("Showing %d benchmarks — more available; raise --limit or use --limit all", len(items)))
	}
	return nil
}

func runBenchmarkView(cmd *cobra.Command, args []string) error {
	id, err := parseID("benchmark", args[0])
	if err != nil {
		return err
	}
	env, err := environment(cmd)
	if err != nil {
		return err
	}
	token, err := requireToken(env)
	if err != nil {
		return err
	}

	raw, err := newClient(cmd, env, token).GetRaw(cmd.Context(), "/benchmarks/"+strconv.FormatInt(id, 10))
	if err != nil {
		return err
	}

	out := cmd.OutOrStdout()
	if jsonOutput(cmd) {
		return ui.JSON(out, raw)
	}

	var b api.Benchmark
	if err := json.Unmarshal(raw, &b); err != nil {
		return fmt.Errorf("unexpected benchmark payload: %w", err)
	}
	render := ui.KeyValues
	if csvOutput(cmd) {
		render = ui.KeyValuesCSV
	}
	return render(out, [][2]string{
		{"ID", strconv.FormatInt(b.ID, 10)},
		{"Type", strPtr(b.Type)},
		{"Abbr", strPtr(b.Abbr)},
		{"Event ID", strconv.FormatInt(b.EventID, 10)},
		{"Base event ID", int64Ptr(b.BaseEventID)},
		{"Mark value", b.Mark.Value},
		{"Mark type", b.Mark.Type},
		{"Mark display", b.Mark.Display},
		{"Mark english", strPtr(b.Mark.English)},
		{"Mark metric", strPtr(b.Mark.Metric)},
		{"Set", b.Set.Name},
		{"Sanctioner", namedRefName(b.Sanctioner)},
		{"Classification", classificationName(b.Classification)},
		{"Season", namedRefName(b.Season)},
		{"Competition year", namedRefName(b.CompetitionYear)},
		{"Level", strPtr(b.Level)},
		{"Team type", strPtr(b.TeamType)},
		{"Team country state code", strPtr(b.TeamCountryStateCode)},
		{"Meet country state code", strPtr(b.MeetCountryStateCode)},
		{"Timing type", strPtr(b.TimingType)},
		{"Legal", boolPtr(b.IsLegal)},
		{"Official", boolPtr(b.IsOfficial)},
		{"Exhibition", boolPtr(b.IsExhibition)},
	})
}

func namedRefName(ref *api.NamedRef) string {
	if ref == nil {
		return ""
	}
	return ref.Name
}

func classificationName(c *api.BenchmarkClassification) string {
	if c == nil {
		return ""
	}
	return c.Name
}
