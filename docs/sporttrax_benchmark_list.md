## sporttrax benchmark list

List benchmarks

```
sporttrax benchmark list [flags]
```

### Examples

```
  sporttrax benchmark list
  sporttrax benchmark list --base-event 1 --team-country-state-code US-UT
  sporttrax benchmark list --level high_school --type qualifying_standard
  sporttrax benchmark list --limit all --csv > standards.csv
```

### Options

```
      --base-event strings               filter by base event ID (comma-separated or repeated)
      --benchmark-set strings            filter by benchmark set ID (comma-separated or repeated)
      --classification strings           filter by classification ID (comma-separated or repeated)
      --competition-year strings         filter by competition year ID (comma-separated or repeated)
      --event strings                    filter by event ID (comma-separated or repeated)
  -h, --help[=true|false]                help for list
      --level string                     filter by level: professional, college, high_school, middle_school, elementary, unattached, hs_unified, club
  -L, --limit string                     maximum benchmarks to fetch, or "all" (default "30")
      --sanctioner strings               filter by sanctioner ID (comma-separated or repeated)
      --season strings                   filter by season ID (comma-separated or repeated)
      --team-country-state-code string   filter by ISO country-state code, e.g. US-UT
      --type strings                     filter by benchmark type: qualifying_standard
      --units string                     unit system for displayed marks: english, metric (default: "units" in config.yaml, else the mark's native form)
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

* [sporttrax benchmark](sporttrax_benchmark.md)	 - Work with benchmarks

