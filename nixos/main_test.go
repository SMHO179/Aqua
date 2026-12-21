package main

import (
	"os"
	"path/filepath"
	"testing"
)

func TestInstallable(t *testing.T) {
	cases := map[string]string{
		"htop": "nixpkgs#htop",
		"python3Packages.requests": "nixpkgs#python3Packages.requests",
		"nixpkgs#hello": "nixpkgs#hello",
		"github:owner/repo#app": "github:owner/repo#app",
		"path:./local-package": "path:./local-package",
	}
	for input, want := range cases {
		if got := installable(input); got != want {
			t.Errorf("installable(%q) = %q, want %q", input, got, want)
		}
	}
}

func TestValidate(t *testing.T) {
	if err := validate([]string{"htop", "ripgrep"}); err != nil {
		t.Fatalf("valid package arguments rejected: %v", err)
	}
	for _, input := range [][]string{
		{"-I"},
		{"bad name"},
		{"bad\nname"},
		{"semi;colon"},
		{},
	} {
		if err := validate(input); err == nil {
			t.Errorf("validate(%q) unexpectedly succeeded", input)
		}
	}
}

func TestThemes(t *testing.T) {
	for _, name := range []string{"ocean", "sakura", "sunset", "forest", "lavender", "mono"} {
		if _, ok := themes[name]; !ok {
			t.Errorf("missing Aqua theme %q", name)
		}
	}
}

func TestRootProfilePathSupportsModernAndLegacyLayouts(t *testing.T) {
	state := t.TempDir()
	modern := filepath.Join(state, "profiles", "per-user", "root", "profile")
	legacy := filepath.Join(state, "profiles", "default")

	if got := rootProfilePath(state); got != modern {
		t.Fatalf("empty root profile path = %q, want modern path %q", got, modern)
	}

	if err := os.MkdirAll(filepath.Dir(legacy), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(legacy, []byte("legacy"), 0o600); err != nil {
		t.Fatal(err)
	}
	if got := rootProfilePath(state); got != legacy {
		t.Fatalf("legacy root profile path = %q, want %q", got, legacy)
	}

	if err := os.MkdirAll(filepath.Dir(modern), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(modern, []byte("modern"), 0o600); err != nil {
		t.Fatal(err)
	}
	if got := rootProfilePath(state); got != modern {
		t.Fatalf("modern root profile path = %q, want %q", got, modern)
	}
}

func TestProfilePathForUserUsesXDGStateHome(t *testing.T) {
	state := filepath.Join(t.TempDir(), "state")
	want := filepath.Join(state, "nix", "profiles", "profile")
	if got := profilePathForUser(state); got != want {
		t.Fatalf("profilePathForUser() = %q, want %q", got, want)
	}
}
