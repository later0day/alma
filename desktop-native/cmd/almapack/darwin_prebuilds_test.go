package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestDarwinAddonsRejectHostNativeBuilds(t *testing.T) {
	dir := t.TempDir()
	x4Write(t, filepath.Join(dir, "addon", "darwin.node"), x4MachO())
	if err := checkDarwinAddons(dir); err != nil {
		t.Fatal(err)
	}
	for _, extension := range []string{".node", ".dylib"} {
		path := filepath.Join(dir, "host"+extension)
		x4Write(t, path, "\x7fELFhost-compiled-linux-addon")
		if err := checkDarwinAddons(dir); err == nil || !strings.Contains(err.Error(), "not Mach-O") {
			t.Fatalf("host native code was accepted: %v", err)
		}
		if err := os.Remove(path); err != nil {
			t.Fatal(err)
		}
	}
}
