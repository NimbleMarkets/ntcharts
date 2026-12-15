package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestRenderProducesAllPages(t *testing.T) {
	out := t.TempDir()

	m := &Manifest{Groups: []Group{
		{Title: "Lines", Demos: []Demo{
			{Name: "quickstart", Title: "Quickstart", Blurb: "x", Source: "./examples/quickstart"},
		}},
		{Title: "Heatmap", Demos: []Demo{
			{Name: "heatmap-perlin", Title: "Heatmap (Perlin)", Blurb: "Press <kbd>F</kbd> to cycle", Source: "./examples/heatmap/perlin"},
		}},
		{Title: "Shaders", Demos: []Demo{
			{Name: "shaders-tinygo", Title: "GPU Shaders (TinyGo)", Blurb: "z", Source: "./examples/shaders", Toolchain: "tinygo"},
		}},
	}}

	if err := renderSite(m, "../../web/_templates", out, "v2.10.0"); err != nil {
		t.Fatalf("renderSite: %v", err)
	}

	// Landing page exists, contains demos in nav and latest release badge.
	mustContain(t, filepath.Join(out, "index.html"),
		"Quickstart", "Heatmap (Perlin)", `href="/ntcharts/demos/quickstart/"`,
		`href="https://github.com/NimbleMarkets/ntcharts/blob/v2.10.0/CHANGELOG.md"`,
		`class="sidebar-version"`, ">v2.10.0</a>")

	// Per-demo pages exist with correct active marker and release badge.
	mustContain(t, filepath.Join(out, "demos", "quickstart", "index.html"),
		"Quickstart", "sidebar-link-active",
		`https://github.com/NimbleMarkets/ntcharts/tree/v2/examples/quickstart`,
		`href="https://github.com/NimbleMarkets/ntcharts/blob/v2.10.0/CHANGELOG.md"`)

	mustContain(t, filepath.Join(out, "demos", "heatmap-perlin", "index.html"),
		"Heatmap (Perlin)", "sidebar-link-active")

	// Blurbs are authored in the manifest and may carry inline HTML such as
	// <kbd>; they must reach the page unescaped, on the landing page and the
	// demo page alike.
	mustContain(t, filepath.Join(out, "index.html"), "Press <kbd>F</kbd> to cycle")
	mustContain(t, filepath.Join(out, "demos", "heatmap-perlin", "index.html"), "Press <kbd>F</kbd> to cycle")

	// Native commands use the module owning the source, even for TinyGo demos.
	mustContain(t, filepath.Join(out, "demos", "quickstart", "index.html"),
		"go run github.com/NimbleMarkets/ntcharts/examples/v2/quickstart@latest")
	mustContain(t, filepath.Join(out, "demos", "shaders-tinygo", "index.html"),
		"tinygo build -target=wasm", "TinyGo "+tinygoVersion)

	// Each page loads the wasm_exec shim matching its toolchain.
	mustContain(t, filepath.Join(out, "demos", "quickstart", "index.html"), `src="/ntcharts/_assets/wasm_exec.js"`)
	mustContain(t, filepath.Join(out, "demos", "shaders-tinygo", "index.html"), `src="/ntcharts/_assets/wasm_exec_tinygo.js"`)
}

func TestRenderOmitsVersionBadgeWhenEmptyAndRejectsInvalidVersion(t *testing.T) {
	out := t.TempDir()
	m := &Manifest{Groups: []Group{
		{Title: "Lines", Demos: []Demo{
			{Name: "quickstart", Title: "Quickstart", Blurb: "x", Source: "./examples/quickstart"},
		}},
	}}

	if err := renderSite(m, "../../web/_templates", out, ""); err != nil {
		t.Fatalf("renderSite empty version: %v", err)
	}
	b, err := os.ReadFile(filepath.Join(out, "index.html"))
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(b), "sidebar-version") {
		t.Fatalf("expected sidebar-version badge to be omitted when version is empty")
	}

	if err := renderSite(m, "../../web/_templates", out, "v2.10.0/../../evil"); err == nil {
		t.Fatalf("expected invalid version string to be rejected")
	}
}

func TestLatestReleasedVersion(t *testing.T) {
	tests := []struct {
		name      string
		changelog string
		want      string
	}{
		{
			name:      "dated top heading",
			changelog: "# CHANGELOG\n\n## v2.10.0 (2026-12-14)\n\n * item\n\n## v2.9.0 (2026-10-28)\n",
			want:      "v2.10.0",
		},
		{
			name:      "skips leading unreleased heading",
			changelog: "# CHANGELOG\n\n## v2.11.0 (unreleased)\n\n * wip\n\n## v2.10.0 (2026-12-14)\n",
			want:      "v2.10.0",
		},
		{
			name:      "only unreleased heading",
			changelog: "# CHANGELOG\n\n## v2.0.0 (unreleased)\n",
			want:      "",
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := latestReleasedVersion(strings.NewReader(tc.changelog))
			if err != nil {
				t.Fatalf("latestReleasedVersion: %v", err)
			}
			if got != tc.want {
				t.Fatalf("latestReleasedVersion = %q, want %q", got, tc.want)
			}
		})
	}

	repoVersion, err := loadReleasedVersionFile("../../CHANGELOG.md")
	if err != nil {
		t.Fatalf("loadReleasedVersionFile(../../CHANGELOG.md): %v", err)
	}
	if !releaseVersionRE.MatchString(repoVersion) {
		t.Fatalf("repo CHANGELOG.md returned invalid version %q", repoVersion)
	}
}

func mustContain(t *testing.T, path string, needles ...string) {
	t.Helper()
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read %s: %v", path, err)
	}
	for _, n := range needles {
		if !strings.Contains(string(b), n) {
			t.Errorf("%s missing %q", path, n)
		}
	}
}
