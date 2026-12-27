// Command ci-macos-artifacts writes Alma update metadata for externally
// signed macOS archives, using the same feed and blockmap implementations
// as almapack. It neither signs nor publishes artifacts.
package main

import (
	"crypto/sha512"
	"encoding/base64"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"time"

	"github.com/yetone/alma/desktop-native/internal/nupdate"
)

func main() {
	dir := flag.String("dir", "", "external packager's output directory")
	arch := flag.String("arch", "", "arm64 or amd64")
	version := flag.String("version", "", "the bundled app version")
	flag.Parse()
	if *dir == "" || (*arch != "arm64" && *arch != "amd64") || *version == "" {
		panic("-dir, -arch and -version are required")
	}
	feed := &nupdate.Feed{Version: *version, Product: nupdate.Product,
		ReleaseDate: time.Now().UTC().Format("2006-01-02T15:04:05.000Z")}
	for _, extension := range []string{"zip", "dmg"} {
		matches, err := filepath.Glob(filepath.Join(*dir, "*."+extension))
		must(err)
		if len(matches) != 1 {
			panic(fmt.Sprintf("expected one %s in %s, got %v", extension, *dir, matches))
		}
		name := nupdate.ArtifactName(*version, "darwin", *arch, extension)
		path := filepath.Join(*dir, name)
		if matches[0] != path {
			must(os.Rename(matches[0], path))
		}
		file, err := os.Open(path)
		must(err)
		hash := sha512.New()
		size, err := io.Copy(hash, file)
		must(file.Close())
		must(err)
		sum := base64.StdEncoding.EncodeToString(hash.Sum(nil))
		feed.Files = append(feed.Files, nupdate.File{URL: name, SHA512: sum, Size: size})
		if extension == "zip" {
			feed.Path, feed.SHA512 = name, sum
		}
		blockmap, err := nupdate.MakeBlockmapFile(path)
		must(err)
		data, err := blockmap.Marshal()
		must(err)
		must(os.WriteFile(path+".blockmap", data, 0o644))
	}
	must(os.WriteFile(filepath.Join(*dir, nupdate.FeedName("latest", "darwin", *arch)), feed.Marshal(), 0o644))
}

func must(err error) {
	if err != nil {
		panic(err)
	}
}
