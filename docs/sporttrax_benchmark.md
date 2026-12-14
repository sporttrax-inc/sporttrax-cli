## sporttrax benchmark

Work with benchmarks

### Synopsis

Browse qualifying standards and other benchmarks results can be
measured against.

Use a benchmark's ID with `sporttrax result list --benchmark <id>` to find
results that earned it, or resolve benchmark_id from a result's
met_qualifying_standard achievement.

### Options

```
  -h, --help[=true|false]   help for benchmark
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

* [sporttrax](sporttrax.md)	 - SportTrax command-line interface
* [sporttrax benchmark list](sporttrax_benchmark_list.md)	 - List benchmarks
* [sporttrax benchmark view](sporttrax_benchmark_view.md)	 - View a single benchmark

