package reftest

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"image"
	"image/png"
	"os"
	"path/filepath"
	"slices"
	"strings"
)

// ShotsDir is the folder at ember's root where Chrome's pictures are kept
// between runs, unless EMBER_REFTEST_SHOTS names another, which several
// worktrees can share: a picture is written whole under its key, so runs at
// once don't read a half one. Git ignores it, and task reftest:chrome:clean
// empties it.
const ShotsDir = ".chrome/shots"

// emberModule is the module line of ember's go.mod.
const emberModule = "module github.com/lantervale/ember"

// ShotsFolder is where Chrome's pictures are kept: named, from
// EMBER_REFTEST_SHOTS, when it is set, else ShotsDir at the root of the
// module from is in, the nearest folder up with a go.mod, which must be
// ember's.
func ShotsFolder(named, from string) (string, error) {
	if named != "" {
		return named, nil
	}
	dir, err := filepath.Abs(from)
	if err != nil {
		return "", err
	}
	for {
		mod, readErr := os.ReadFile(filepath.Join(dir, "go.mod"))
		if readErr == nil && isEmberModule(mod) {
			return filepath.Join(dir, ShotsDir), nil
		}
		if readErr == nil {
			return "", fmt.Errorf("%s is in another module than ember's", from)
		}
		up := filepath.Dir(dir)
		if up == dir {
			return "", fmt.Errorf("no module holds %s", from)
		}
		dir = up
	}
}

// isEmberModule reports a go.mod that declares ember's module.
func isEmberModule(mod []byte) bool {
	for line := range strings.SplitSeq(string(mod), "\n") {
		if strings.TrimSpace(line) == emberModule {
			return true
		}
	}
	return false
}

// servedVersion is counted in Served: raise it when Handler changes what
// it does to the pages in a way Served doesn't see (Inject, Generics).
const servedVersion = 1

// Shots are Chrome's pictures of the tests kept on disk, in Dir/Key/ by
// the test's path: Chrome's picture of a test only changes with the
// Chrome, the WPT checkout and what Handler serves with its pages, the
// three Key is made of. Without a Key nothing is kept.
type Shots struct {
	Dir, Key string
}

// ShotsKey is the key of the pictures Chrome version chrome takes of the
// checkout at commit wpt, Handler serving served (Served): "" when the
// commit is unknown, a checkout whose pages can't be told apart.
func ShotsKey(chrome int, wpt, served string) string {
	if wpt == "" || wpt == unknownCommit {
		return ""
	}
	sum := sha256.Sum256(fmt.Appendf(nil, "chrome %d\nwpt %s\nserved %s\n", chrome, wpt, served))
	return hex.EncodeToString(sum[:8])
}

// Served is a digest of what Handler adds to every page Chrome shoots:
// the sheet and ember's fonts of chromeSheet, MonospaceFace, the size,
// and servedVersion.
func Served() string {
	sheet, files := chromeSheet()
	h := sha256.New()
	fmt.Fprintf(h, "%d\n%dx%d\n%s\n%s\n", servedVersion, Width, Height, sheet, MonospaceFace)
	names := make([]string, 0, len(files))
	for name := range files {
		names = append(names, name)
	}
	slices.Sort(names)
	for _, name := range names {
		fmt.Fprintf(h, "%s %d\n", name, len(files[name]))
		h.Write(files[name])
	}
	return hex.EncodeToString(h.Sum(nil)[:8])
}

func (s Shots) file(test string) string {
	return filepath.Join(s.Dir, s.Key, filepath.FromSlash(test)+".png")
}

// Get is Chrome's picture of test, if kept.
func (s Shots) Get(test string) (image.Image, bool) {
	if s.Key == "" {
		return nil, false
	}
	pic, err := LoadPNG(s.file(test))
	return pic, err == nil
}

// Put keeps pic as Chrome's picture of test.
func (s Shots) Put(test string, pic image.Image) error {
	if s.Key == "" {
		return nil
	}
	file := s.file(test)
	if err := os.MkdirAll(filepath.Dir(file), 0o750); err != nil {
		return err
	}
	tmp, err := os.CreateTemp(filepath.Dir(file), ".shot-*")
	if err != nil {
		return err
	}
	if err = png.Encode(tmp, pic); err != nil {
		_ = tmp.Close()
		_ = os.Remove(tmp.Name())
		return err
	}
	if err = tmp.Close(); err != nil {
		_ = os.Remove(tmp.Name())
		return err
	}
	return os.Rename(tmp.Name(), file)
}
