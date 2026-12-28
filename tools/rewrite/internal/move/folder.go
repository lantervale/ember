package move

import (
	"bytes"
	"errors"
	"fmt"
	"go/ast"
	"go/token"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
)

// relocate gives the imports of a folder that moves their new path, and
// the uses of one whose package changes name its new name. It says how
// many places changed.
func (s *sheet) relocate(kept []spec) (int, error) {
	changed := 0
	for i := range kept {
		to, moves := s.moves.folder(kept[i].path)
		if !moves {
			continue
		}
		old, name := packageName(kept[i].path), packageName(to)
		uses := s.uses(kept[i])
		kept[i].path = to
		kept[i].text = strconv.Quote(to)
		changed++
		if aliased(kept[i]) {
			kept[i].text = kept[i].Name.Name + " " + kept[i].text
			continue
		}
		if name == old {
			continue
		}
		if s.taken(name, uses, kept) {
			name = "ember" + name
			kept[i].text = name + " " + kept[i].text
		}
		if s.taken(name, uses, kept) {
			return 0, fmt.Errorf("no free name for %s", to)
		}
		for _, pos := range uses {
			start := s.offset(pos)
			s.edits = append(s.edits, edit{start: start, end: start + len(old), text: name})
		}
		changed += len(uses)
	}

	return changed, nil
}

// uses are where the file names the package i imports, but for what rules
// move elsewhere.
func (s *sheet) uses(i spec) []token.Pos {
	var uses []token.Pos
	ast.Inspect(s.file, func(n ast.Node) bool {
		sel, ok := n.(*ast.SelectorExpr)
		if !ok || s.packageOf(sel.X) != i.pkg {
			return true
		}
		if _, moves := s.moves.symbols[symbol{i.path, sel.Sel.Name}]; !moves {
			uses = append(uses, sel.Pos())
		}

		return false
	})

	return uses
}

// rename gives the file its package's new name when its folder moves, and
// the comment that presents the package too. It says how many places
// changed.
func (s *sheet) rename() int {
	path := s.pkg.path()
	if s.pkg.external() {
		path = s.pkg.ForTest
	}
	to, moves := s.moves.folder(path)
	old, name := packageName(path), packageName(to)
	if !moves || old == name || strings.TrimSuffix(s.file.Name.Name, "_test") != old {
		return 0
	}
	start := s.offset(s.file.Name.Pos())
	s.edits = append(s.edits, edit{start: start, end: start + len(old), text: name})
	if s.file.Doc == nil {
		return 1
	}
	first := s.offset(s.file.Doc.Pos())
	presents := []byte("Package " + old + " ")
	at := bytes.Index(s.source[first:start], presents)
	if at < 0 {
		return 1
	}
	at += first + len("Package ")
	s.edits = append(s.edits, edit{start: at, end: at + len(old), text: name})

	return 2
}

// home is the folder of the module where the package at importPath is,
// from the module's own, false for a package of another module.
func (r *run) home(importPath string) (string, bool) {
	folder, inside := strings.CutPrefix(importPath, r.module+"/")

	return folder, inside
}

// moduleOf is the path of the module in dir.
func moduleOf(dir string) (string, error) {
	text, err := os.ReadFile(filepath.Join(dir, "go.mod"))
	if err != nil {
		return "", err
	}
	for line := range strings.Lines(string(text)) {
		if path, ok := strings.CutPrefix(line, "module "); ok {
			return strings.Trim(strings.TrimSpace(path), `"`), nil
		}
	}

	return "", errors.New("go.mod names no module")
}

// folderReady reports why the folder rule moves cannot: its new place is
// taken, or neither place is there. A folder whose package left, keeping
// what is no Go (a pin, a script), is no longer there to move.
func (r *run) folderReady(rule Rule) error {
	if rule.Merge != nil {
		return r.mergeReady(rule)
	}
	from, _ := r.home(rule.From)
	to, _ := r.home(rule.To)
	old := holdsGo(filepath.Join(r.dir, from))
	moved := exists(filepath.Join(r.dir, to))
	switch {
	case old && moved:
		return fmt.Errorf("rule %s: both %s and %s are there", rule.Name, from, to)
	case !old && !moved:
		return fmt.Errorf("rule %s: neither %s nor %s is there", rule.Name, from, to)
	}

	return nil
}

func exists(path string) bool {
	_, err := os.Stat(path)

	return err == nil
}

// holdsGo reports whether a Go file is under path, at any depth.
func holdsGo(path string) bool {
	found := false
	_ = filepath.WalkDir(path, func(file string, d os.DirEntry, err error) error { // a folder that is not there holds none
		if err != nil {
			return err
		}
		if d.IsDir() || filepath.Ext(file) != ".go" {
			return nil
		}
		found = true

		return filepath.SkipAll
	})

	return found
}

// moveFolders moves the folders of the module that rules move, once their
// files are written.
func (r *run) moveFolders() error {
	for _, rule := range r.moves.folders {
		from, inside := r.home(rule.From)
		old := filepath.Join(r.dir, from)
		if !inside || !holdsGo(old) {
			continue
		}
		if rule.Merge != nil {
			if err := r.mergeFolder(rule); err != nil {
				return err
			}
			continue
		}
		to, _ := r.home(rule.To)
		moved := filepath.Join(r.dir, to)
		if err := os.MkdirAll(filepath.Dir(moved), 0o755); err != nil {
			return err
		}
		if err := os.Rename(old, moved); err != nil {
			return err
		}
	}

	return nil
}

// aboutTheMoves is what has the old names because it is about them: this
// tool and its page.
//
//nolint:gochecknoglobals // a constant list
var aboutTheMoves = []string{"tools/rewrite", "docs/design/rewrite-tool.md"}

// mentions lists where the module still names a folder that moves: in a
// string, a comment, a page or a script. What stands there may be about a
// file that has gone somewhere else, so a person reads it.
func (r *run) mentions() error {
	if len(r.moves.folders) == 0 {
		return nil
	}

	return filepath.WalkDir(r.dir, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			if slices.Contains(aboutTheMoves, r.local(path)) {
				return filepath.SkipDir
			}

			return enterPages(r.dir, path, d.Name())
		}
		if r.removed[path] || !d.Type().IsRegular() || slices.Contains(aboutTheMoves, r.local(path)) {
			return nil
		}
		text, changed := r.written[path]
		if !changed {
			text, err = os.ReadFile(path) //nolint:gosec // the module's own files, as they are
			if err != nil {
				return err
			}
		}
		if bytes.IndexByte(text[:min(len(text), 8000)], 0) < 0 {
			r.mentionsIn(path, text)
		}

		return nil
	})
}

func (r *run) mentionsIn(path string, text []byte) {
	for _, rule := range r.moves.folders {
		folder, inside := r.home(rule.From)
		if !inside {
			folder = short(rule.From)
		}
		number := 0
		for line := range bytes.Lines(text) {
			number++
			at := indexOf(line, folder)
			if at < 0 {
				continue
			}
			left := Left{
				File:   r.local(path),
				Line:   number,
				Column: at + 1,
				Name:   folder,
				Why:    "the folder named by hand",
			}
			r.report.Left = append(r.report.Left, left)
		}
	}
}

// indexOf is where line names folder, and not one whose name only starts
// or ends the same, or -1.
func indexOf(line []byte, folder string) int {
	for from := 0; ; {
		at := bytes.Index(line[from:], []byte(folder))
		if at < 0 {
			return -1
		}
		start, end := from+at, from+at+len(folder)
		if (start == 0 || !ofAName(line[start-1])) && (end == len(line) || !ofAName(line[end])) {
			return start
		}
		from = end
	}
}

func ofAName(c byte) bool {
	letter := c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z'

	return letter || c >= '0' && c <= '9' || c == '_' || c == '-'
}
