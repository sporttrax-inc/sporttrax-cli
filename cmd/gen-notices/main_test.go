package main

import (
	"slices"
	"testing"
)

// linkedModules must cover every release target OS so THIRD_PARTY_NOTICES.md
// stays identical across developer machines and CI, and ships complete
// attributions for Windows/Linux/macOS binaries alike.
func TestLinkedModulesCoversAllReleaseTargets(t *testing.T) {
	mods, err := linkedModules("github.com/sporttrax-inc/sporttrax-cli/cmd/sporttrax")
	if err != nil {
		t.Fatalf("linkedModules: %v", err)
	}
	paths := make([]string, 0, len(mods))
	for _, m := range mods {
		paths = append(paths, m.Path)
	}
	for _, want := range []string{
		"github.com/godbus/dbus/v5",            // Linux-only (go-keyring)
		"github.com/danieljoos/wincred",        // Windows-only (go-keyring)
		"github.com/inconshreveable/mousetrap", // Windows-only (cobra)
		"github.com/erikgeiser/coninput",       // Windows-only (bubbletea)
		"github.com/mattn/go-localereader",     // Windows-only (bubbletea)
	} {
		if !slices.Contains(paths, want) {
			t.Errorf("linkedModules missing platform-conditional dependency %q", want)
		}
	}
	if _, missing, err := render(mods); err != nil {
		t.Fatalf("render: %v", err)
	} else if len(missing) > 0 {
		t.Fatalf("missing license files for linked modules: %v", missing)
	}
}
