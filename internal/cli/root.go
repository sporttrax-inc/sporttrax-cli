package cli

import (
	"context"
	"errors"
	"fmt"
	"os"

	"github.com/spf13/cobra"

	"github.com/sporttrax-inc/sporttrax-cli/internal/api"
	"github.com/sporttrax-inc/sporttrax-cli/internal/auth"
	"github.com/sporttrax-inc/sporttrax-cli/internal/config"
	"github.com/sporttrax-inc/sporttrax-cli/internal/ui"
)

const (
	// EnvAPIURL overrides the API base URL when --api-url is not passed.
	EnvAPIURL = "SPORTTRAX_API_URL"
	// EnvEnvironment selects a named environment when --env is not passed.
	EnvEnvironment = "SPORTTRAX_ENV"

	defaultEnvironment = "production"
)

var rootCmd = &cobra.Command{
	Use:           "sporttrax",
	Short:         "SportTrax command-line interface",
	Long:          "sporttrax is a fast, cross-platform CLI for the SportTrax APIs.",
	SilenceUsage:  true,
	SilenceErrors: true,
	PersistentPreRun: func(cmd *cobra.Command, args []string) {
		if noColor, _ := cmd.Flags().GetBool("no-color"); noColor {
			os.Setenv("NO_COLOR", "1") // honored by lipgloss/termenv
		}
	},
}

// Execute runs the root command under ctx (cancelled on Ctrl-C/SIGTERM).
func Execute(ctx context.Context) error {
	return rootCmd.ExecuteContext(ctx)
}

// Root exposes the command tree for documentation generation (cmd/gen-docs).
func Root() *cobra.Command {
	return rootCmd
}

func init() {
	// Keep flag defaults static so generated docs (`make docs`) never bake
	// in a developer's shell environment and tests can override env vars
	// with t.Setenv. Env fallbacks are read at runtime when a flag is unset.
	rootCmd.PersistentFlags().String("env", defaultEnvironment,
		"named environment: production, staging, testing, or one from config.yaml (env: "+EnvEnvironment+")")
	rootCmd.PersistentFlags().String("api-url", "",
		"base URL override for the SportTrax API, https only (http is allowed for localhost); takes precedence over --env (env: "+EnvAPIURL+")")
	rootCmd.PersistentFlags().Bool("json", false, "output as JSON instead of formatted text")
	rootCmd.PersistentFlags().Bool("csv", false, "output as CSV with a header row (for spreadsheets)")
	rootCmd.MarkFlagsMutuallyExclusive("json", "csv")
	rootCmd.PersistentFlags().Bool("insecure", false,
		"skip TLS certificate verification (self-signed dev instances only; refused for the stock environments)")
	rootCmd.PersistentFlags().Bool("verbose", false,
		"log API requests to stderr (env: SPORTTRAX_DEBUG)")
	rootCmd.PersistentFlags().Bool("no-color", false,
		"disable color and styling (NO_COLOR is also honored)")
}

// displayUnits resolves the mark display unit system: --units flag, then
// config.yaml, then "" (native). Affects rendering only, never JSON.
func displayUnits(cmd *cobra.Command) (string, error) {
	units, _ := cmd.Flags().GetString("units")
	if units == "" {
		units = config.Units()
	}
	if units != "" && units != "english" && units != "metric" {
		return "", fmt.Errorf("invalid units %q: must be english or metric", units)
	}
	return units, nil
}

// requireToken resolves the stored token for env's host, with a
// login-hinting error (exit code 4) when absent.
func requireToken(env config.Environment) (string, error) {
	host, err := api.Host(env.APIURL)
	if err != nil {
		return "", err
	}
	token, _, err := auth.Token(host)
	if errors.Is(err, auth.ErrNotFound) {
		return "", fmt.Errorf("not logged in to %s — run `sporttrax auth login`: %w", host, err)
	}
	return token, err
}

// newClient builds the API client for cmd's environment, wiring verbose
// logging and user-facing warnings to stderr.
func newClient(cmd *cobra.Command, env config.Environment, token string) *api.Client {
	c := api.New(env.APIURL, token, env.Insecure)
	c.Warn = cmd.ErrOrStderr()
	verbose := os.Getenv("SPORTTRAX_DEBUG") != ""
	if cmd.Flags().Changed("verbose") {
		verbose, _ = cmd.Flags().GetBool("verbose")
	}
	if verbose {
		c.Verbose = cmd.ErrOrStderr()
	}
	return c
}

// jsonOutput reports whether --json was requested.
func jsonOutput(cmd *cobra.Command) bool {
	j, _ := cmd.Flags().GetBool("json")
	return j
}

// csvOutput reports whether --csv was requested. Mutually exclusive with
// --json: --json is the data contract, CSV is a spreadsheet convenience.
func csvOutput(cmd *cobra.Command) bool {
	c, _ := cmd.Flags().GetBool("csv")
	return c
}

// rejectStructuredFlags refuses --json and --csv on commands that do not
// produce structured data output (no silent no-ops).
func rejectStructuredFlags(cmd *cobra.Command) error {
	if jsonOutput(cmd) {
		return fmt.Errorf("--json is not supported by %s", cmd.CommandPath())
	}
	if csvOutput(cmd) {
		return fmt.Errorf("--csv is not supported by %s", cmd.CommandPath())
	}
	return nil
}

// environment resolves the target environment for cmd. Precedence:
// --api-url flag / SPORTTRAX_API_URL (URL override wins), then --env flag /
// SPORTTRAX_ENV, then production.
func environment(cmd *cobra.Command) (config.Environment, error) {
	apiURL := os.Getenv(EnvAPIURL)
	if cmd.Flags().Changed("api-url") {
		apiURL, _ = cmd.Flags().GetString("api-url")
	}

	var env config.Environment
	if apiURL != "" {
		// A raw URL override starts fresh so settings like insecure: true
		// or pusher config never leak in from --env / SPORTTRAX_ENV.
		env = config.Environment{APIURL: apiURL}
	} else {
		name := envOr(EnvEnvironment, defaultEnvironment)
		if cmd.Flags().Changed("env") {
			name, _ = cmd.Flags().GetString("env")
		}
		resolved, err := config.Resolve(name)
		if err != nil {
			return config.Environment{}, err
		}
		env = resolved
	}
	// Every request carries the user's token, so the transport is checked
	// before any client is built: no plaintext HTTP off-machine.
	if err := api.ValidateBaseURL(env.APIURL); err != nil {
		return config.Environment{}, err
	}
	flagInsecure, _ := cmd.Flags().GetBool("insecure")
	if flagInsecure {
		env.Insecure = true
	}
	if env.Insecure {
		if err := checkInsecure(cmd, env.APIURL, flagInsecure); err != nil {
			return config.Environment{}, err
		}
	}
	return env, nil
}

// checkInsecure applies the policy for disabling TLS verification.
// Self-signed certificates are a local-development concern, so silence is
// earned only there: config.yaml consent stays quiet for the local
// machine, every other host warns on every command, and the stock
// environments — which have real certificates — are refused outright so a
// stray config edit cannot silently expose a production token.
func checkInsecure(cmd *cobra.Command, apiURL string, fromFlag bool) error {
	host, err := api.Host(apiURL)
	if err != nil {
		return err
	}
	switch {
	case config.IsBuiltinHost(host):
		return fmt.Errorf(
			"refusing to disable TLS certificate verification for %s: it has a valid certificate — remove `insecure` for this environment", host)
	case !api.IsLoopbackHost(host):
		fmt.Fprintf(cmd.ErrOrStderr(),
			"warning: TLS certificate verification disabled for %s — your token is exposed to interception\n", ui.Sanitize(host))
	case fromFlag:
		fmt.Fprintln(cmd.ErrOrStderr(), "warning: TLS certificate verification disabled")
	}
	return nil
}

func envOr(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
