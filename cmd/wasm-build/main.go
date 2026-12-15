package main

import (
	"flag"
	"fmt"
	"log"
)

func main() {
	manifestPath := flag.String("manifest", "web/demos.yaml", "path to demos manifest")
	changelogPath := flag.String("changelog", "CHANGELOG.md", "path to CHANGELOG.md for latest release version")
	tmplDir := flag.String("templates", "web/_templates", "path to templates dir")
	outDir := flag.String("out", "web", "output directory")
	skipWasm := flag.Bool("skip-wasm", false, "skip GOOS=js GOARCH=wasm builds (HTML/CSS only)")
	skipAssets := flag.Bool("skip-assets", false, "skip booba runtime asset copy")
	skipTinyGo := flag.Bool("skip-tinygo", false, "leave out demos that need the TinyGo toolchain")
	flag.Parse()

	m, err := loadManifestFile(*manifestPath)
	if err != nil {
		log.Fatalf("manifest: %v", err)
	}
	if *skipTinyGo {
		m = m.WithoutTinyGo()
	}
	var tinygoBin string
	if m.HasTinyGo() && (!*skipWasm || !*skipAssets) {
		if tinygoBin, err = findTinyGo(); err != nil {
			log.Fatalf("tinygo: %v", err)
		}
	}
	fmt.Printf("[wasm-build] %d demos across %d groups\n",
		len(m.AllDemos()), len(m.Groups))

	if !*skipWasm {
		if err := compileAll(m, *outDir, tinygoBin); err != nil {
			log.Fatalf("compile: %v", err)
		}
	}
	if !*skipAssets {
		if err := copyAssets(*outDir); err != nil {
			log.Fatalf("copy assets: %v", err)
		}
		if m.HasTinyGo() {
			if err := copyTinyGoAssets(*outDir, tinygoBin); err != nil {
				log.Fatalf("copy tinygo assets: %v", err)
			}
		}
	}
	version, err := loadReleasedVersionFile(*changelogPath)
	if err != nil {
		log.Fatalf("changelog: %v", err)
	}
	if err := renderSite(m, *tmplDir, *outDir, version); err != nil {
		log.Fatalf("render: %v", err)
	}
	fmt.Println("[wasm-build] done")
}
