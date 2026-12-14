// Package auth stores and resolves the SportTrax personal access token.
//
// Resolution order: SPORTTRAX_API_TOKEN env var, then the OS keychain, then
// a hosts.json config file (the fallback for headless machines without a
// keychain). Keychain and file entries are keyed by API host so tokens for
// production and staging can coexist.
package auth

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"unicode"

	"github.com/zalando/go-keyring"

	"github.com/sporttrax-inc/sporttrax-cli/internal/api"
	"github.com/sporttrax-inc/sporttrax-cli/internal/config"
)

const (
	// EnvToken overrides all stored tokens when set.
	EnvToken       = "SPORTTRAX_API_TOKEN" //nolint:gosec // env var name, not a credential
	keyringService = "sporttrax-cli"
)

// Source identifies where a token was found or stored.
type Source string

const (
	SourceEnv      Source = "environment variable"
	SourceKeychain Source = "system keychain"
	SourceFile     Source = "config file"
	SourceNone     Source = ""
)

// ErrNotFound is returned when no token is stored for a host.
var ErrNotFound = errors.New("no token found")

// ErrHostNotAllowed is returned when SPORTTRAX_API_TOKEN is set but the
// target host is not one the user has vouched for.
var ErrHostNotAllowed = errors.New("token not allowed for this host")

// ValidateToken trims surrounding whitespace from a personal access token and
// rejects empty values, internal whitespace, or control characters that would
// produce an invalid Authorization header.
func ValidateToken(raw string) (string, error) {
	token := strings.TrimSpace(raw)
	if token == "" {
		return "", errors.New("no token provided")
	}
	for _, r := range token {
		if r < 0x20 || r == 0x7f || unicode.IsSpace(r) {
			return "", errors.New("invalid token: must not contain whitespace or control characters")
		}
	}
	return token, nil
}

// envTokenAllowed reports whether the SPORTTRAX_API_TOKEN env var may be
// sent to host. Stored tokens are keyed by host and so can only ever reach
// the host they were saved for; the env var has no such binding, which
// would otherwise let any `--api-url` (or SPORTTRAX_API_URL) aim a
// production token at an arbitrary server. It is honored only for hosts
// the user has declared — a stock environment, one from config.yaml, or
// the local machine.
func envTokenAllowed(host string) (bool, error) {
	if api.IsLoopbackHost(host) {
		return true, nil
	}
	hosts, err := config.KnownHosts()
	if err != nil {
		return false, err
	}
	for _, h := range hosts {
		if strings.EqualFold(h, host) {
			return true, nil
		}
	}
	return false, nil
}

// Token returns the token for host and where it came from.
func Token(host string) (string, Source, error) {
	host = strings.ToLower(host)
	rawEnvToken := os.Getenv(EnvToken)
	envToken := strings.TrimSpace(rawEnvToken)
	if envToken != "" {
		allowed, err := envTokenAllowed(host)
		if err != nil {
			return "", SourceNone, err
		}
		if allowed {
			valid, err := ValidateToken(envToken)
			if err != nil {
				return "", SourceNone, fmt.Errorf("%s: %w", EnvToken, err)
			}
			return valid, SourceEnv, nil
		}
		// Not allowed here, but a stored token is bound to this host by
		// construction, so it is still safe to fall through to one.
	}
	if t, source, ok := storedToken(host); ok {
		valid, err := ValidateToken(t)
		if err != nil {
			return "", SourceNone, fmt.Errorf("stored token for %s: %w", host, err)
		}
		return valid, source, nil
	}
	if envToken != "" {
		return "", SourceNone, fmt.Errorf(
			"%s is set but %s is not a known environment — declare it under `environments:` in config.yaml, or log in to it with `sporttrax auth login`: %w",
			EnvToken, host, ErrHostNotAllowed)
	}
	return "", SourceNone, ErrNotFound
}

// storedToken looks up the host-keyed token: keychain first, config file
// fallback.
func storedToken(host string) (string, Source, bool) {
	if t, err := keyring.Get(keyringService, host); err == nil && t != "" {
		return t, SourceKeychain, true
	}
	if t, err := fileToken(host); err == nil && t != "" {
		return t, SourceFile, true
	}
	return "", SourceNone, false
}

// Save stores the token for host, preferring the OS keychain and falling
// back to the config file. It returns where the token was stored. The
// config file always records the host (with an empty token when the real
// one is in the keychain) so StoredHosts can enumerate environments.
func Save(host, token string) (Source, error) {
	host = strings.ToLower(host)
	valid, err := ValidateToken(token)
	if err != nil {
		return SourceNone, err
	}
	token = valid
	keyringErr := keyring.Set(keyringService, host, token)
	if keyringErr == nil {
		if err := saveFileToken(host, ""); err != nil {
			// Roll back the keychain write so Save never leaves a
			// half-committed credential behind on error.
			_ = keyring.Delete(keyringService, host)
			return SourceNone, err
		}
		return SourceKeychain, nil
	}
	hosts, path, err := readHosts()
	if err != nil {
		return SourceNone, err
	}
	// If this host already has a keychain marker, refuse to silently fall
	// back to a plaintext file: when the keychain unlocks later, the old
	// keychain token would shadow the new file token while leaving the new
	// secret sitting in plaintext on disk.
	if existing, ok := hosts[host]; ok && existing.Token == "" {
		return SourceNone, fmt.Errorf(
			"system keychain unavailable for %s (which already uses keychain storage); unlock the keychain or log out before retrying: %w",
			host, keyringErr)
	}
	hosts[host] = hostEntry{Token: token}
	if err := writeHosts(path, hosts); err != nil {
		return SourceNone, err
	}
	return SourceFile, nil
}

// StoredHosts returns the hosts that have a stored login, best-effort.
func StoredHosts() []string {
	hosts, _, err := readHosts()
	if err != nil {
		return nil
	}
	names := make([]string, 0, len(hosts))
	for h := range hosts {
		names = append(names, h)
	}
	return names
}

// Delete removes the stored token for host from the keychain and config
// file. It returns the sources a token was actually removed from.
func Delete(host string) ([]Source, error) {
	host = strings.ToLower(host)
	var removed []Source
	keyringErr := keyring.Delete(keyringService, host)
	if keyringErr == nil {
		removed = append(removed, SourceKeychain)
	}
	hosts, path, err := readHosts()
	if err != nil {
		return removed, err
	}
	if entry, ok := hosts[host]; ok {
		// An empty token marks a keychain-backed entry. If deleting from the
		// keychain failed for a reason other than ErrNotFound (e.g., locked
		// keychain), keep the marker and fail rather than reporting success
		// while the credential remains active in the keychain.
		if entry.Token == "" && keyringErr != nil && !errors.Is(keyringErr, keyring.ErrNotFound) {
			return removed, fmt.Errorf("removing token for %s from system keychain: %w", host, keyringErr)
		}
		delete(hosts, host)
		if err := writeHosts(path, hosts); err != nil {
			return removed, err
		}
		// An empty token was just the host marker for a keychain entry,
		// not a token removal worth reporting.
		if entry.Token != "" {
			removed = append(removed, SourceFile)
		}
	}
	return removed, nil
}

// Mask returns a display-safe form of a token.
func Mask(token string) string {
	runes := []rune(token)
	if len(runes) < 12 {
		return "****"
	}
	return string(runes[:4]) + "…" + string(runes[len(runes)-4:])
}

// ConfigFile returns the path of the fallback token file.
func ConfigFile() (string, error) {
	dir, err := config.Dir()
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, "hosts.json"), nil
}

type hostEntry struct {
	Token string `json:"token"`
}

func readHosts() (map[string]hostEntry, string, error) {
	path, err := ConfigFile()
	if err != nil {
		return nil, "", err
	}
	hosts := map[string]hostEntry{}
	data, err := os.ReadFile(path) //nolint:gosec // fixed path from ConfigFile, not user input
	if errors.Is(err, os.ErrNotExist) {
		return hosts, path, nil
	}
	if err != nil {
		return nil, path, err
	}
	restrict(path)
	raw := map[string]hostEntry{}
	if err := json.Unmarshal(data, &raw); err != nil {
		return nil, path, fmt.Errorf("parsing %s: %w", path, err)
	}
	for k, v := range raw {
		hosts[strings.ToLower(k)] = v
	}
	return hosts, path, nil
}

func writeHosts(path string, hosts map[string]hostEntry) error {
	if len(hosts) == 0 {
		err := os.Remove(path)
		if errors.Is(err, os.ErrNotExist) {
			return nil
		}
		return err
	}
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return err
	}
	data, err := json.MarshalIndent(hosts, "", "  ")
	if err != nil {
		return err
	}
	// Write via a 0600 temp file in the same directory and rename into
	// place so updates are atomic and never expose a plaintext token
	// through an existing hosts.json that had looser permissions.
	tmp, err := os.CreateTemp(dir, ".hosts-*.json.tmp")
	if err != nil {
		return err
	}
	tmpPath := tmp.Name()
	cleanup := true
	defer func() {
		if cleanup {
			_ = os.Remove(tmpPath)
		}
	}()
	if runtime.GOOS != "windows" {
		if err := tmp.Chmod(0o600); err != nil {
			_ = tmp.Close()
			return err
		}
	}
	if _, err := tmp.Write(data); err != nil {
		_ = tmp.Close()
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	if err := os.Rename(tmpPath, path); err != nil {
		return err
	}
	cleanup = false
	return nil
}

// restrict narrows path to owner-only when it is readable by anyone else,
// best-effort: on Windows the mode bits are not meaningful and the
// keychain is the primary store there anyway. Uses Lstat so symlinks are
// never followed to chmod another target.
func restrict(path string) {
	info, err := os.Lstat(path)
	if err != nil || info.Mode()&os.ModeSymlink != 0 || info.Mode().Perm()&0o077 == 0 {
		return
	}
	_ = os.Chmod(path, 0o600)
}

func fileToken(host string) (string, error) {
	hosts, _, err := readHosts()
	if err != nil {
		return "", err
	}
	return hosts[host].Token, nil
}

func saveFileToken(host, token string) error {
	hosts, path, err := readHosts()
	if err != nil {
		return err
	}
	hosts[host] = hostEntry{Token: token}
	return writeHosts(path, hosts)
}
