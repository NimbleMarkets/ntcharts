package main

import (
	"bufio"
	"fmt"
	"html/template"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"strings"
)

var (
	datedReleaseHeadingRE = regexp.MustCompile(`^## (v[0-9]+\.[0-9]+\.[0-9]+) \([0-9]{4}-[0-9]{2}-[0-9]{2}\)\s*$`)
	releaseVersionRE      = regexp.MustCompile(`^v[0-9]+\.[0-9]+\.[0-9]+$`)
)

// latestReleasedVersion returns the latest dated release tag (e.g. "v2.10.0")
// from CHANGELOG.md, skipping any leading "(unreleased)" section.
func latestReleasedVersion(r io.Reader) (string, error) {
	sc := bufio.NewScanner(r)
	for sc.Scan() {
		if m := datedReleaseHeadingRE.FindStringSubmatch(sc.Text()); m != nil {
			return m[1], nil
		}
	}
	if err := sc.Err(); err != nil {
		return "", err
	}
	return "", nil
}

func loadReleasedVersionFile(path string) (string, error) {
	if path == "" {
		return "", nil
	}
	f, err := os.Open(path)
	if err != nil {
		return "", err
	}
	defer f.Close()
	return latestReleasedVersion(f)
}

func renderSite(m *Manifest, tmplDir, outDir, version string) error {
	if version != "" && !releaseVersionRE.MatchString(version) {
		return fmt.Errorf("invalid release version %q", version)
	}

	funcs := template.FuncMap{
		"trimPrefix": strings.TrimPrefix,
	}

	parse := func(name string) (*template.Template, error) {
		return template.New("").Funcs(funcs).ParseFiles(
			filepath.Join(tmplDir, "sidebar.html.tmpl"),
			filepath.Join(tmplDir, name),
		)
	}

	// Landing page.
	indexTmpl, err := parse("index.html.tmpl")
	if err != nil {
		return fmt.Errorf("parse index template: %w", err)
	}
	if err := writeTemplate(indexTmpl, "index.html.tmpl",
		filepath.Join(outDir, "index.html"),
		map[string]any{"Manifest": m, "Active": "", "Version": version}); err != nil {
		return err
	}

	// Per-demo pages.
	demoTmpl, err := parse("demo.html.tmpl")
	if err != nil {
		return fmt.Errorf("parse demo template: %w", err)
	}
	for _, d := range m.AllDemos() {
		dst := filepath.Join(outDir, "demos", d.Name, "index.html")
		if err := writeTemplate(demoTmpl, "demo.html.tmpl", dst,
			map[string]any{"Manifest": m, "Active": d.Name, "Demo": d, "Version": version}); err != nil {
			return fmt.Errorf("render demo %q: %w", d.Name, err)
		}
	}
	return nil
}

func writeTemplate(t *template.Template, entryName, dst string, data any) error {
	if err := os.MkdirAll(filepath.Dir(dst), 0o755); err != nil {
		return err
	}
	f, err := os.Create(dst)
	if err != nil {
		return err
	}
	defer f.Close()
	if err := t.ExecuteTemplate(io.Writer(f), entryName, data); err != nil {
		return fmt.Errorf("execute %s: %w", entryName, err)
	}
	return nil
}
