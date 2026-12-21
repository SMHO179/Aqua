package main

import "testing"

func TestInstallable(t *testing.T) {
	cases := map[string]string{
		"htop": "nixpkgs#htop",
		"python3Packages.requests": "nixpkgs#python3Packages.requests",
		"nixpkgs#hello": "nixpkgs#hello",
		"github:owner/repo#app": "github:owner/repo#app",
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
