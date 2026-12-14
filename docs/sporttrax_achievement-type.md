## sporttrax achievement-type

Work with achievement types

### Synopsis

Browse the achievement catalog — the types of achievements a result
can earn (personal record, season record, qualifying standard, ...).

Use the type values with `sporttrax result list --achievement`.

### Options

```
  -h, --help[=true|false]   help for achievement-type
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
* [sporttrax achievement-type list](sporttrax_achievement-type_list.md)	 - List achievement types

