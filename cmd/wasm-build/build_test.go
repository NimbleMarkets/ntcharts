package main

import (
	"strings"
	"testing"
)

func TestBuildCommandPerToolchain(t *testing.T) {
	goDemo := Demo{Name: "shaders", Source: "./examples/shaders"}
	name, args := buildCommand(goDemo, "web/demos/shaders/app.wasm", "go", "tinygo")
	if name != "go" || strings.Join(args, " ") != "build -o web/demos/shaders/app.wasm ./examples/shaders" {
		t.Errorf("go: %s %v", name, args)
	}

	tg := Demo{Name: "shaders-tinygo", Source: "./examples/shaders", Toolchain: "tinygo"}
	name, args = buildCommand(tg, "web/demos/shaders-tinygo/app.wasm", "go", "/opt/tinygo/bin/tinygo")
	joined := strings.Join(args, " ")
	if name != "/opt/tinygo/bin/tinygo" || !strings.HasPrefix(joined, "build -target=wasm") ||
		!strings.Contains(joined, "-opt=2") || !strings.Contains(joined, "-no-debug") ||
		!strings.Contains(joined, "-gc=boehm") ||
		!strings.HasSuffix(joined, "-o web/demos/shaders-tinygo/app.wasm ./examples/shaders") {
		t.Errorf("tinygo: %s %v", name, args)
	}
}

func TestTinygoToolchainOverride(t *testing.T) {
	cases := []struct {
		goVer, gotoolchain, want string
	}{
		{"go1.26.8", "", ""},
		{"go1.26.11", "auto", ""},
		{"go1.27.0", "", tinygoGoToolchain},
		{"go1.27.5", "auto", tinygoGoToolchain},
		{"go1.28rc1", "", tinygoGoToolchain},
		{"go1.27.5", "go1.26.10", ""},
		{"go1.27.5", "local", ""},
		{"devel", "", ""},
	}
	for _, tc := range cases {
		if got := tinygoToolchainOverride(tc.goVer, tc.gotoolchain); got != tc.want {
			t.Errorf("tinygoToolchainOverride(%q, %q) = %q, want %q", tc.goVer, tc.gotoolchain, got, tc.want)
		}
	}
}
