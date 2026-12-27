package main

import (
	"os"
	"path/filepath"
	"testing"
)

func TestBundleOnlyRejectsReleaseOptions(t *testing.T) {
	for _, change := range []func(*packer){
		func(p *packer) { p.goos = "linux" },
		func(p *packer) { p.selfTest = true },
		func(p *packer) { p.dmg = true },
		func(p *packer) { p.identity = "Developer ID Application: test" },
		func(p *packer) { p.x4.requireSigning = true },
	} {
		p := &packer{goos: "darwin", bundleOnly: true}
		change(p)
		if p.bundleOptions() == nil {
			t.Fatalf("accepted release options with an unfinished bundle: %+v", p)
		}
	}
	if err := (&packer{goos: "darwin", bundleOnly: true}).bundleOptions(); err != nil {
		t.Fatal(err)
	}
}

func TestExplicitMacHelpersFailInsteadOfFallingBack(t *testing.T) {
	p := &packer{goos: "darwin", goarch: "arm64", macHelpers: t.TempDir(), repo: t.TempDir()}
	for _, h := range x4MacHelpers {
		x4Write(t, filepath.Join(p.repo, h.dir, h.app, "Contents", "Info.plist"), "<plist/>")
	}
	if p.x4StageMacHelpers(t.TempDir()) == nil {
		t.Fatal("missing explicit helpers fell back to checkout apps")
	}
	if p.ah1StageActivityHelpers(t.TempDir()) == nil {
		t.Fatal("missing explicit activity helpers were silently omitted")
	}
	for _, h := range x4MacHelpers {
		app := filepath.Join(p.macHelpers, h.dir, h.app)
		x4Write(t, filepath.Join(app, "Contents", "Info.plist"), "<plist/>")
		x4Write(t, filepath.Join(app, "Contents", "MacOS", "helper"), x4MachO())
	}
	for _, name := range []string{"alma-ocr", "alma-input-monitor", "alma-browser-tab"} {
		x4Write(t, filepath.Join(p.macHelpers, "activity-helpers", p.goarch, name), x4MachO())
		x4Write(t, filepath.Join(p.macHelpers, "activity-helpers", p.goarch, name+".swift"), "// source from the build\n")
	}
	srv := t.TempDir()
	if err := p.x4StageMacHelpers(srv); err != nil {
		t.Fatal(err)
	}
	if err := p.ah1StageActivityHelpers(srv); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(srv, "resources", "activity-helpers", "alma-ocr.swift")); err != nil {
		t.Fatal(err)
	}
	if err := os.Remove(filepath.Join(p.macHelpers, "activity-helpers", p.goarch, "alma-input-monitor.swift")); err != nil {
		t.Fatal(err)
	}
	if p.ah1StageActivityHelpers(t.TempDir()) == nil {
		t.Fatal("a binary without its exact source was accepted")
	}
}
