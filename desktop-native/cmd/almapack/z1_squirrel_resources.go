package main

import (
	"fmt"
	"os"
	"path/filepath"
)

// z1SquirrelResourceLayout keeps Squirrel's old relaunch path while letting
// cross-platform signers seal the script-only stand-in as a resource. It is
// not a code framework: rcodesign omits it from the outer Frameworks seal,
// which Apple's strict verifier then reports as an added file. Only the
// explicitly external (-bundle-only) packaging path needs this layout.
func z1SquirrelResourceLayout(app string) error {
	fw := filepath.Join(app, "Contents", "Frameworks", "Squirrel.framework")
	resources := filepath.Join(app, "Contents", "Resources")
	dest := filepath.Join(resources, "Squirrel.framework")
	const target = "../Resources/Squirrel.framework"
	if link, err := os.Readlink(fw); err == nil {
		if link != target {
			return fmt.Errorf("unexpected Squirrel stand-in link: %q", link)
		}
		return z1CheckSquirrelStandIn(dest)
	}
	if err := z1CheckSquirrelStandIn(fw); err != nil {
		return err
	}
	if _, err := os.Lstat(dest); !os.IsNotExist(err) {
		return fmt.Errorf("Squirrel resource destination must not exist: %s", dest)
	}
	if err := os.MkdirAll(resources, 0o755); err != nil {
		return err
	}
	if err := os.Rename(fw, dest); err != nil {
		return err
	}
	return os.Symlink(target, fw)
}

func z1CheckSquirrelStandIn(fw string) error {
	for name, want := range map[string]string{"Info.plist": z1SquirrelPlist, "ShipIt": z1ShipIt} {
		path := filepath.Join(fw, "Versions", "A", "Resources", name)
		got, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		if string(got) != want {
			return fmt.Errorf("refusing to relocate an unknown Squirrel framework: %s", path)
		}
	}
	return nil
}
