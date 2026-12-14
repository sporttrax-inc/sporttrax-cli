package config

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func writeConfig(t *testing.T, content string) {
	t.Helper()
	dir := t.TempDir()
	t.Setenv("XDG_CONFIG_HOME", dir)
	t.Setenv("HOME", dir)
	t.Setenv("AppData", dir)
	path, err := File()
	if err != nil {
		t.Fatalf("File: %v", err)
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
}

func TestBuiltinsWithoutConfigFile(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("XDG_CONFIG_HOME", dir)
	t.Setenv("HOME", dir)
	t.Setenv("AppData", dir)

	env, err := Resolve("testing")
	if err != nil {
		t.Fatalf("Resolve: %v", err)
	}
	if env.APIURL != "https://testing.sporttrax.com" || env.Pusher.Cluster != "us3" {
		t.Fatalf("unexpected builtin: %+v", env)
	}
}

func TestCustomEnvironmentAndPartialOverride(t *testing.T) {
	writeConfig(t, `
environments:
  ultra:
    api_url: https://ultra.sporttrax.dev
    insecure: true
    pusher:
      app_key: 1aeac22772e92e87b632
  production:
    pusher:
      app_key: prodkey123456
`)

	ultra, err := Resolve("ultra")
	if err != nil {
		t.Fatalf("Resolve ultra: %v", err)
	}
	if ultra.APIURL != "https://ultra.sporttrax.dev" || ultra.Pusher.AppKey != "1aeac22772e92e87b632" || !ultra.Insecure {
		t.Fatalf("unexpected custom env: %+v", ultra)
	}

	// Insecure must never leak into environments that don't set it.
	if tst, err := Resolve("testing"); err != nil || tst.Insecure {
		t.Fatalf("testing should not be insecure: %+v err=%v", tst, err)
	}

	// A partial override keeps the builtin URL and cluster defaults.
	prod, err := Resolve("production")
	if err != nil {
		t.Fatalf("Resolve production: %v", err)
	}
	if prod.APIURL != "https://sporttrax.com" || prod.Pusher.AppKey != "prodkey123456" || prod.Pusher.Cluster != "us3" {
		t.Fatalf("partial override lost fields: %+v", prod)
	}
}

func TestUnknownEnvironmentListsKnown(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("XDG_CONFIG_HOME", dir)
	t.Setenv("HOME", dir)
	t.Setenv("AppData", dir)

	_, err := Resolve("nope")
	if err == nil {
		t.Fatal("want error for unknown environment")
	}
	for _, name := range []string{"production", "staging", "testing"} {
		if !strings.Contains(err.Error(), name) {
			t.Fatalf("error should list %q: %v", name, err)
		}
	}
}

func TestIsBuiltinHostIgnoresPort(t *testing.T) {
	for _, host := range []string{
		"sporttrax.com",
		"sporttrax.com:443",
		"SPORTTRAX.COM:443",
		"sporttrax.com.",
		"sporttrax.com.:443",
		"staging.sporttrax.com:443",
		"staging.sporttrax.com.",
		"testing.sporttrax.com:8443",
		"testing.sporttrax.com.",
	} {
		if !IsBuiltinHost(host) {
			t.Errorf("IsBuiltinHost(%q) = false, want true", host)
		}
	}
	for _, host := range []string{
		"example.com",
		"example.com:443",
		"evil-sporttrax.com:443",
		"localhost:8555",
	} {
		if IsBuiltinHost(host) {
			t.Errorf("IsBuiltinHost(%q) = true, want false", host)
		}
	}
}

func TestDirIgnoresRelativeXDGConfigHome(t *testing.T) {
	if filepath.Separator != '/' {
		t.Skip("XDG_CONFIG_HOME is Unix-only")
	}
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("XDG_CONFIG_HOME", "relative/path")

	dir, err := Dir()
	if err != nil {
		t.Fatalf("Dir: %v", err)
	}
	want := filepath.Join(home, ".config", "sporttrax-cli")
	if dir != want {
		t.Fatalf("Dir() = %q, want %q (relative XDG_CONFIG_HOME must be ignored)", dir, want)
	}
}

func TestLoadRefusesWorldWritableConfig(t *testing.T) {
	if filepath.Separator != '/' {
		t.Skip("mode bits are not meaningful on Windows")
	}
	writeConfig(t, "environments:\n  local:\n    api_url: https://local.example\n")
	path, err := File()
	if err != nil {
		t.Fatalf("File: %v", err)
	}
	if err := os.Chmod(path, 0o666); err != nil {
		t.Fatalf("Chmod: %v", err)
	}
	if _, err := Load(); err == nil || !strings.Contains(err.Error(), "world-writable") {
		t.Fatalf("Load() must refuse world-writable config.yaml, got err=%v", err)
	}
}
