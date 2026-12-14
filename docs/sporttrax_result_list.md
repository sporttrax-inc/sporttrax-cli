## sporttrax result list

List results for a meet, athlete, or team

### Synopsis

List results. At least one anchor filter is required: --meet,
--athlete, or --team.

ID filters accept a single ID, a comma-separated list, or repeated flags
(up to 50 IDs per filter). Comparing or sorting by mark (--mark,
--mark-lte, --mark-gte, --sort mark/-mark) requires --event or
--base-event resolving to a single mark type.

```
sporttrax result list [flags]
```

### Examples

```
  sporttrax result list --meet 4821
  sporttrax result list --meet 4821 --bib 314
  sporttrax result list --meet 4821 --base-event 1 --mark-lte 11.00 --sort mark
  sporttrax result list --meet 4821 --achievement personal_record,tied_personal_record
  sporttrax result list --athlete 992 --sport track --round finals
  sporttrax result list --team 55 --from 2026-06-01 --sort -at
  sporttrax result list --meet 4821 --official true --json | jq '.[].place'
```

### Options

```
      --achievement strings      filter by achievement type: personal_record, tied_personal_record, season_record, tied_season_record, met_qualifying_standard
      --athlete strings          anchor: filter by athlete ID (comma-separated or repeated, max 50)
      --base-event strings       filter by base event ID (comma-separated or repeated, max 50)
      --benchmark strings        filter by benchmark ID earned (comma-separated or repeated, max 50)
      --bib int                  filter by contestant bib number (requires --meet)
      --event strings            filter by event ID (comma-separated or repeated, max 50)
      --from string              results on or after this date (YYYY-MM-DD)
      --gender string            filter by gender: male, female, mixed
  -h, --help[=true|false]        help for list
      --invalid-status strings   filter by invalid status: dns, fs, dnf, dq, scr, nm
      --level string             filter by level: professional, college, high_school, middle_school, elementary, unattached, hs_unified, club
  -L, --limit string             maximum results to fetch, or "all" (default "30")
      --mark string              filter by exact mark (requires --event or --base-event)
      --mark-gte string          filter by mark >= value (requires --event or --base-event)
      --mark-lte string          filter by mark <= value (requires --event or --base-event)
      --mark-unit string         unit system for --mark* comparisons: metric, english (default metric)
      --meet strings             anchor: filter by meet ID (comma-separated or repeated, max 50)
      --official string          filter by official status: true, false
      --relay string             filter by relay results: true, false
      --round string             filter by round: finals, semi_finals, quarter_finals, prelims
      --sort string              sort order: at, -at, place, -place, id, -id, mark, -mark (default id)
      --sport string             filter by sport: track, xc, road
      --team strings             anchor: filter by team ID (comma-separated or repeated, max 50)
      --to string                results on or before this date (YYYY-MM-DD)
      --units string             unit system for displayed marks: english, metric (default: "units" in config.yaml, else the mark's native form)
      --valid string             filter by valid status: true, false
```

### Options inherited from parent commands

```
      --api-url string          base URL override for the SportTrax API, https only (http is allowed for localhost); takes precedence over --env (env: SPORTTRAX_API_URL)
      --csv[=true|false]        output as CSV with a header row (for spreadsheets)
      --env string              named environment: production, staging, testing, or one from config.yaml (env: SPORTTRAX_ENV) (default "production")
      --insecure[=true|false]   skip TLS certificate verification (self-signed dev instances only; refused for the stock environments)
      --json[=true|false]       output as JSON instead of formatted text
      --no-color[=true|false]   disable color and styling (NO_COLOR is also honored)
      --verbose[=true|false]    log API requests to stderr (env: SPORTTRAX_DEBUG)
```

### SEE ALSO

* [sporttrax result](sporttrax_result.md)	 - Work with results

