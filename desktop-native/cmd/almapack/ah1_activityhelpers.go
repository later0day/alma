package main

import (
	"fmt"
	"os"
	"path/filepath"
	"runtime"
)

// The Activity Recorder's Swift helpers (OCR, input monitor, browser tab)
// were only ever compiled on the user's Mac with /usr/bin/swiftc, which a
// Mac without the Command Line Tools does not have: the recorder kept its
// screenshots but never read a word of them (Discord: zevin_zh). They are
// built here instead, by server-go's cmd/activity-helpers, into
// alma-server/resources/activity-helpers, each beside the source it was
// built from; both recorders use one while its source is theirs and fall
// back to swiftc otherwise. A build that fails ships without them (the
// recorder compiles as before), with a warning.
func (p *packer) ah1StageActivityHelpers(srv string) error {
	if p.goos != "darwin" {
		return nil
	}
	out := filepath.Join(srv, "resources", "activity-helpers")
	if p.macHelpers != "" {
		from := filepath.Join(p.macHelpers, "activity-helpers", p.goarch)
		for _, name := range []string{"alma-ocr", "alma-input-monitor", "alma-browser-tab"} {
			if !x4IsMachO(filepath.Join(from, name)) || !exists(filepath.Join(from, name+".swift")) {
				return fmt.Errorf("-mac-helpers: missing activity helper %s and its source in %s", name, from)
			}
		}
		if err := os.RemoveAll(out); err != nil {
			return err
		}
		return copyTree(from, out)
	}
	if runtime.GOOS != "darwin" {
		logf("warning: the Activity Recorder's helpers need macOS (swiftc) to build; shipping without them")
		return nil
	}
	if err := os.RemoveAll(out); err != nil {
		logf("warning: activity helpers: %v", err)
		return nil
	}
	env := []string{"GOTOOLCHAIN=" + runtime.Version(), "CGO_ENABLED=0"}
	err := command(filepath.Join(p.repo, "server-go"), env, "go", "run", "./cmd/activity-helpers",
		"-out", out, "-arch", p.goarch, "-macos", macMinimumSystemVersion)
	if err != nil {
		os.RemoveAll(out)
		logf("warning: the Activity Recorder's helpers do not build (%v); shipping without them", err)
		return nil
	}
	logf("Staged %s", filepath.Join("alma-server", "resources", "activity-helpers"))
	return nil
}
