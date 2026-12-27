package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

// ShipIt relaunches the updated app through
// Contents/Frameworks/Squirrel.framework/Resources/ShipIt: the stand-in is
// there, executable, and opens the app holding it.
func TestZ1SquirrelStub(t *testing.T) {
	dir := t.TempDir()
	if err := z1SquirrelStub(dir); err != nil {
		t.Fatal(err)
	}
	if err := z1SquirrelStub(dir); err != nil { // a second packaging run
		t.Fatal(err)
	}
	shipIt := filepath.Join(dir, "Squirrel.framework", "Resources", "ShipIt")
	st, err := os.Stat(shipIt)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(dir, "Squirrel.framework", "Resources", "Info.plist")); err != nil {
		t.Fatal(err)
	}
	if runtime.GOOS == "windows" {
		return // no executable bits; the stub ships in macOS packages
	}
	if st.Mode().Perm()&0o111 == 0 {
		t.Fatalf("ShipIt is not executable: %v", st.Mode())
	}
	script := strings.Replace(z1ShipIt, "exec /usr/bin/open", "echo", 1)
	app := "/Applications/My Alma.app"
	for _, entry := range []string{"Frameworks", "Resources"} {
		out, err := exec.Command("/bin/sh", "-c", script, app+"/Contents/"+entry+"/Squirrel.framework/Resources/ShipIt", "___launch___", "file:///x/").Output()
		if err != nil {
			t.Fatal(err)
		}
		if got := strings.TrimSpace(string(out)); got != app {
			t.Fatalf("ShipIt via %s opens %q, want %q", entry, got, app)
		}
	}
}

func TestZ1SquirrelResourceLayout(t *testing.T) {
	app := filepath.Join(t.TempDir(), "My Alma.app")
	frameworks := filepath.Join(app, "Contents", "Frameworks")
	if err := z1SquirrelStub(frameworks); err != nil {
		t.Fatal(err)
	}
	for range 2 {
		if err := z1SquirrelResourceLayout(app); err != nil {
			t.Fatal(err)
		}
	}
	legacy := filepath.Join(frameworks, "Squirrel.framework", "Resources", "ShipIt")
	resolved, err := filepath.EvalSymlinks(legacy)
	if err != nil {
		t.Fatal(err)
	}
	canonicalApp, err := filepath.EvalSymlinks(app)
	if err != nil {
		t.Fatal(err)
	}
	want := filepath.Join(canonicalApp, "Contents", "Resources", "Squirrel.framework", "Versions", "A", "Resources", "ShipIt")
	if resolved != want {
		t.Fatalf("relaunch entry resolves to %q, want %q", resolved, want)
	}
	if st, err := os.Stat(legacy); err != nil || st.Mode().Perm()&0o111 == 0 {
		t.Fatalf("legacy relaunch entry is not executable: %v %v", st, err)
	}
}

func TestZ1SquirrelResourceLayoutRejectsUnknownFramework(t *testing.T) {
	app := t.TempDir()
	frameworks := filepath.Join(app, "Contents", "Frameworks")
	if err := z1SquirrelStub(frameworks); err != nil {
		t.Fatal(err)
	}
	script := filepath.Join(frameworks, "Squirrel.framework", "Resources", "ShipIt")
	if err := os.WriteFile(script, []byte("another implementation"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := z1SquirrelResourceLayout(app); err == nil {
		t.Fatal("relocated a framework other than the generated stand-in")
	}
	if _, err := os.Stat(script); err != nil {
		t.Fatal("changed the rejected framework:", err)
	}
}
