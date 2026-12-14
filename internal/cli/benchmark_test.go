package cli

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/sporttrax-inc/sporttrax-cli/internal/auth"
)

func stubCatalogExtrasAPI(t *testing.T) (*httptest.Server, *atomic.Int32, *atomic.Value) {
	t.Helper()
	var requests atomic.Int32
	var lastQuery atomic.Value
	mux := http.NewServeMux()
	mux.HandleFunc("/public-api/v1/benchmarks", func(w http.ResponseWriter, r *http.Request) {
		requests.Add(1)
		lastQuery.Store(r.URL.Query())
		w.Header().Set("Content-Type", "application/json")
		if r.URL.Query().Get("cursor") == "" {
			fmt.Fprint(w, `{
				"data": [
					{"id": 42, "type": "qualifying_standard", "abbr": "SQ", "event_id": 1, "base_event_id": 1,
					 "mark": {"value": "11.00", "type": "time", "display": "11.00", "english": "11.00e", "metric": "11.00m"},
					 "set": {"id": 5, "name": "2026 State Standards", "description": null},
					 "sanctioner": {"id": 3, "name": "UHSAA"},
					 "classification": {"id": 8, "name": "5A", "country_code": "US", "state_code": "UT"},
					 "season": {"id": 2, "name": "Outdoor"},
					 "competition_year": {"id": 9, "name": "2026"},
					 "level": "high_school", "team_country_state_code": "US-UT",
					 "is_legal": true, "is_official": true, "is_exhibition": false,
					 "future_field": "surprise"}
				],
				"links": {"next": "/public-api/v1/benchmarks?cursor=p2"}
			}`)
			return
		}
		fmt.Fprint(w, `{
			"data": [
				{"id": 43, "type": "qualifying_standard", "abbr": "AQ", "event_id": 2, "base_event_id": 1,
				 "mark": {"value": "12.50", "type": "time", "display": "12.50"},
				 "set": {"id": 5, "name": "2026 State Standards", "description": null},
				 "sanctioner": null, "classification": null, "season": null,
				 "future_field": "surprise"}
			],
			"links": {"next": null}
		}`)
	})
	mux.HandleFunc("/public-api/v1/benchmarks/42", func(w http.ResponseWriter, r *http.Request) {
		requests.Add(1)
		w.Header().Set("Content-Type", "application/json")
		fmt.Fprint(w, `{"id": 42, "type": "qualifying_standard", "abbr": "SQ", "event_id": 1, "base_event_id": 1,
			"mark": {"value": "11.00", "type": "time", "display": "11.00", "english": "11.00", "metric": "11.00"},
			"set": {"id": 5, "name": "2026 State Standards", "description": null},
			"sanctioner": {"id": 3, "name": "UHSAA"},
			"classification": {"id": 8, "name": "5A", "country_code": "US", "state_code": "UT"},
			"season": {"id": 2, "name": "Outdoor"},
			"competition_year": {"id": 9, "name": "2026"},
			"level": "high_school", "team_type": "school",
			"team_country_state_code": "US-UT", "meet_country_state_code": null,
			"timing_type": "fat", "is_legal": true, "is_official": true, "is_exhibition": false,
			"future_field": "surprise"}`)
	})
	mux.HandleFunc("/public-api/v1/achievement-types", func(w http.ResponseWriter, r *http.Request) {
		requests.Add(1)
		lastQuery.Store(r.URL.Query())
		w.Header().Set("Content-Type", "application/json")
		fmt.Fprint(w, `{"data": [
			{"type": "personal_record", "abbr": "PR", "name": "Personal Record", "description": "Athlete's all-time best", "future_field": "surprise"},
			{"type": "met_qualifying_standard", "abbr": "QS", "name": "Qualifying Standard", "description": "Met a qualifying standard", "future_field": "surprise"}
		]}`)
	})
	srv := httptest.NewServer(mux)
	t.Cleanup(srv.Close)
	return srv, &requests, &lastQuery
}

func TestBenchmarkListTSVJSONAndLimit(t *testing.T) {
	setupCLITest(t)
	srv, requests, _ := stubCatalogExtrasAPI(t)

	out, _, err := runCommand(t, "--api-url", srv.URL, "benchmark", "list", "--limit", "1", "--units", "metric")
	if err != nil {
		t.Fatalf("benchmark list: %v", err)
	}
	if requests.Load() != 1 {
		t.Fatalf("limit 1 satisfied by page 1; want 1 request, got %d", requests.Load())
	}
	wantRow := "42\tSQ\t2026 State Standards\t1\t11.00m\t5A\tUHSAA\tOutdoor"
	if got := strings.TrimSpace(out); got != wantRow {
		t.Fatalf("row = %q, want %q", got, wantRow)
	}

	out, _, err = runCommand(t, "--api-url", srv.URL, "benchmark", "list", "--json")
	if err != nil {
		t.Fatalf("benchmark list --json: %v", err)
	}
	var items []map[string]any
	if err := json.Unmarshal([]byte(out), &items); err != nil {
		t.Fatalf("invalid JSON: %v", err)
	}
	if len(items) != 2 || items[0]["future_field"] != "surprise" {
		t.Fatalf("server fields must pass through verbatim: %v", items)
	}
}

func TestBenchmarkListFiltersAndValidation(t *testing.T) {
	setupCLITest(t)
	srv, requests, lastQuery := stubCatalogExtrasAPI(t)

	_, _, err := runCommand(t, "--api-url", srv.URL, "benchmark", "list",
		"--event", "1,2", "--base-event", "1", "--benchmark-set", "5",
		"--sanctioner", "3", "--season", "2", "--classification", "8",
		"--competition-year", "9", "--level", "high_school",
		"--team-country-state-code", "US-UT", "--type", "qualifying_standard")
	if err != nil {
		t.Fatalf("benchmark list with filters: %v", err)
	}
	q := lastQuery.Load().(url.Values)
	for param, want := range map[string]string{
		"filter[event_id]":                "1,2",
		"filter[base_event_id]":           "1",
		"filter[benchmark_set_id]":        "5",
		"filter[sanctioner_id]":           "3",
		"filter[season_id]":               "2",
		"filter[classification_id]":       "8",
		"filter[competition_year_id]":     "9",
		"filter[level]":                   "high_school",
		"filter[team_country_state_code]": "US-UT",
		"filter[type]":                    "qualifying_standard",
	} {
		if got := q.Get(param); got != want {
			t.Fatalf("%s = %q, want %q", param, got, want)
		}
	}

	requests.Store(0)
	for _, args := range [][]string{
		{"benchmark", "list", "--level", "varsity"},
		{"benchmark", "list", "--type", "bogus"},
		{"benchmark", "list", "--event", "0"},
		{"benchmark", "list", "--sanctioner", "-1"},
	} {
		if _, _, err := runCommand(t, append([]string{"--api-url", srv.URL}, args...)...); err == nil {
			t.Errorf("%v must fail validation", args)
		}
	}
	if requests.Load() != 0 {
		t.Fatalf("validation must precede any request, got %d", requests.Load())
	}
}

func TestBenchmarkViewTSVAndJSON(t *testing.T) {
	setupCLITest(t)
	srv, _, _ := stubCatalogExtrasAPI(t)

	out, _, err := runCommand(t, "--api-url", srv.URL, "benchmark", "view", "42")
	if err != nil {
		t.Fatalf("benchmark view: %v", err)
	}
	for _, want := range []string{
		"ID\t42",
		"Type\tqualifying_standard",
		"Abbr\tSQ",
		"Set\t2026 State Standards",
		"Sanctioner\tUHSAA",
		"Classification\t5A",
		"Team country state code\tUS-UT",
		"Legal\ttrue",
		"Exhibition\tfalse",
	} {
		if !strings.Contains(out, want) {
			t.Fatalf("benchmark view missing %q:\n%s", want, out)
		}
	}

	out, _, err = runCommand(t, "--api-url", srv.URL, "benchmark", "view", "42", "--json")
	if err != nil {
		t.Fatalf("benchmark view --json: %v", err)
	}
	var rec map[string]any
	if err := json.Unmarshal([]byte(out), &rec); err != nil {
		t.Fatalf("invalid JSON: %v", err)
	}
	if rec["future_field"] != "surprise" {
		t.Fatalf("server fields must pass through verbatim: %v", rec)
	}
}

func TestAchievementTypeListTSVJSONAndAuth(t *testing.T) {
	setupCLITest(t)
	srv, _, lastQuery := stubCatalogExtrasAPI(t)

	out, _, err := runCommand(t, "--api-url", srv.URL, "achievement-type", "list")
	if err != nil {
		t.Fatalf("achievement-type list: %v", err)
	}
	if q := lastQuery.Load().(url.Values); len(q) != 0 {
		t.Fatalf("achievement-type list must not send pagination params, got %v", q)
	}
	lines := strings.Split(strings.TrimSpace(out), "\n")
	if len(lines) != 2 || lines[0] != "personal_record\tPR\tPersonal Record\tAthlete's all-time best" {
		t.Fatalf("unexpected rows: %q", out)
	}

	out, _, err = runCommand(t, "--api-url", srv.URL, "achievement-type", "list", "--json")
	if err != nil {
		t.Fatalf("achievement-type list --json: %v", err)
	}
	var items []map[string]any
	if err := json.Unmarshal([]byte(out), &items); err != nil {
		t.Fatalf("invalid JSON: %v", err)
	}
	if len(items) != 2 || items[0]["future_field"] != "surprise" {
		t.Fatalf("server fields must pass through verbatim: %v", items)
	}

	t.Setenv("SPORTTRAX_API_TOKEN", "")
	for _, args := range [][]string{
		{"benchmark", "list"},
		{"benchmark", "view", "42"},
		{"achievement-type", "list"},
	} {
		if _, _, err := runCommand(t, append([]string{"--api-url", srv.URL}, args...)...); !errors.Is(err, auth.ErrNotFound) {
			t.Errorf("%v without token must return ErrNotFound, got %v", args, err)
		}
	}
}
