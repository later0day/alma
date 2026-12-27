package main

import (
	"fmt"
	"io/fs"
	"os/exec"
	"path/filepath"
	"strings"
)

// All Darwin runtime addons ship their prebuilds in npm platform packages
// or prebuilds/ except better-sqlite3, whose install script downloads a
// Node-ABI-specific GitHub release. Run that downloader alone: it honors
// npm_config_platform/arch/target without dlopening or compiling the result.
// Native loads and real PTY/SQLite operations are required on the target Mac.
func installDarwinPrebuilds(lib string, env []string) error {
	node, err := exec.LookPath("node")
	if err != nil {
		return err
	}
	nm := filepath.Join(lib, "node_modules")
	downloader := filepath.Join(nm, "prebuild-install", "bin.js")
	if err := command(filepath.Join(nm, "better-sqlite3"), env, node, downloader); err != nil {
		return fmt.Errorf("better-sqlite3 Darwin prebuild is unavailable (host compilation is not supported): %w", err)
	}
	return nil
}

// Architecture checks intentionally ignore formats for other operating
// systems. Runtime .node/.dylib files have a stronger requirement: a Mac
// must never get a host ELF addon accidentally produced by an install hook.
func checkDarwinAddons(nm string) error {
	return filepath.WalkDir(nm, func(path string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if !entry.Type().IsRegular() || (!strings.HasSuffix(path, ".node") && !strings.HasSuffix(path, ".dylib")) {
			return nil
		}
		if !x4IsMachO(path) {
			return fmt.Errorf("Darwin native module is not Mach-O: %s", path)
		}
		return nil
	})
}
