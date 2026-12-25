package move

import (
	"errors"
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"io/fs"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
)

// Merge is what a rule that moves a folder into a package that exists has
// to be told, both by what the destination has: which of its files and of
// its unexported names make room for the ones that come.
type Merge struct {
	Files map[string]string
	Names map[string]string
}

// merged is the rule of the run that merges a folder, nil without one.
func (m moves) merged() *Rule {
	for i := range m.folders {
		if m.folders[i].Merge != nil {
			return &m.folders[i]
		}
	}

	return nil
}

// mergesAlone refuses a merge run with other rules: what it folds is read
// from the packages as they are.
func mergesAlone(rules []Rule) error {
	merges := slices.ContainsFunc(rules, func(r Rule) bool { return r.Merge != nil })
	if merges && len(rules) > 1 {
		return errors.New("a rule that merges a folder runs alone")
	}

	return nil
}

// goSource is a Go file of a package, read without types.
type goSource struct {
	name string
	file *ast.File
	at   *token.FileSet
}

// sourcesOf are the Go files of dir, those of every build.
func sourcesOf(dir string) ([]goSource, error) {
	names, err := filepath.Glob(filepath.Join(dir, "*.go"))
	if err != nil {
		return nil, err
	}
	sources := make([]goSource, 0, len(names))
	for _, name := range names {
		files := token.NewFileSet()
		file, wrong := parser.ParseFile(files, name, nil, parser.SkipObjectResolution)
		if wrong != nil {
			return nil, wrong
		}
		sources = append(sources, goSource{name: name, file: file, at: files})
	}

	return sources, nil
}

// clashes lists what of the two packages cannot stand in one: a file, a
// name, or a name one declares and the other gives an import.
func (r *run) clashes(rule Rule) ([]Left, error) {
	from, inside := r.home(rule.From)
	if !inside || !exists(filepath.Join(r.dir, from)) {
		return nil, nil
	}
	to, _ := r.home(rule.To)
	files, err := r.fileClashes(rule, from, to)
	if err != nil {
		return nil, err
	}
	names, err := r.nameClashes(rule, from, to)

	return append(files, names...), err
}

func (r *run) fileClashes(rule Rule, from, to string) ([]Left, error) {
	var left []Left
	stays := map[string]bool{}
	home := filepath.Join(r.dir, to)
	err := eachFile(home, func(name string) error {
		if !r.removed[filepath.Join(home, name)] {
			renamed := rule.Merge.fileName(name)
			if stays[renamed] {
				clash := Left{
					File: filepath.ToSlash(filepath.Join(to, name)),
					Name: renamed,
					Why:  "two files get this name",
				}
				left = append(left, clash)
			}
			stays[renamed] = true
		}

		return nil
	})
	if err != nil {
		return nil, err
	}
	err = eachFile(filepath.Join(r.dir, from), func(name string) error {
		if stays[name] {
			why := short(rule.To) + " has a file of this name, to be given another"
			left = append(left, Left{File: filepath.ToSlash(filepath.Join(from, name)), Name: name, Why: why})
		}

		return nil
	})

	return left, err
}

// eachFile calls do with each file under dir, by its path from there.
func eachFile(dir string, do func(name string) error) error {
	return filepath.WalkDir(dir, func(path string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		name, err := filepath.Rel(dir, path)
		if err != nil {
			return err
		}

		return do(name)
	})
}

func (m *Merge) fileName(name string) string {
	if renamed, ok := m.Files[name]; ok {
		return renamed
	}

	return name
}

// half is one of the two packages, its tests' own apart: what it declares
// and what its files call their imports, each by where it is first.
type half struct{ declared, imported map[string]Left }

func (r *run) nameClashes(rule Rule, from, to string) ([]Left, error) {
	coming, err := r.halves(from, rule, false)
	if err != nil {
		return nil, err
	}
	staying, err := r.halves(to, rule, true)
	if err != nil {
		return nil, err
	}

	var left []Left
	for _, tests := range []bool{false, true} {
		comes, stays := coming[tests], staying[tests]
		left = append(left, meet(comes.declared, stays.declared, "both packages declare it")...)
		left = append(left, meet(comes.declared, stays.imported, "the other package's import has this name")...)
		left = append(left, meet(comes.imported, stays.declared, "an import, and the other package declares it")...)
	}

	return left, nil
}

// meet are the names of a that b has too.
func meet(a, b map[string]Left, why string) []Left {
	var left []Left
	for _, name := range slices.Sorted(maps.Keys(a)) {
		if _, both := b[name]; both {
			at := a[name]
			at.Why = why
			left = append(left, at)
		}
	}

	return left
}

// halves are the package in folder and, under true, the one of its external
// tests. The destination is read as the merge leaves it.
func (r *run) halves(folder string, rule Rule, destination bool) (map[bool]half, error) {
	sources, err := sourcesOf(filepath.Join(r.dir, folder))
	if err != nil {
		return nil, err
	}
	halves := map[bool]half{}
	for _, tests := range []bool{false, true} {
		halves[tests] = half{declared: map[string]Left{}, imported: map[string]Left{}}
	}
	for _, s := range sources {
		tests := strings.HasSuffix(s.file.Name.Name, "_test")
		h := halves[tests]
		note := func(names map[string]Left, name string, pos token.Pos) {
			if _, known := names[name]; known || name == "_" || name == "." || name == "init" {
				return
			}
			at := s.at.Position(pos)
			names[name] = Left{File: r.local(s.name), Line: at.Line, Column: at.Column, Name: name}
		}
		folds := destination && !tests
		var gone []ast.Node
		if folds {
			gone = forwarders(s.file, rule.From)
		}
		for _, decl := range s.file.Decls {
			for _, id := range declaredBy(decl) {
				if within(gone, id.Pos()) {
					continue
				}
				name := id.Name
				if renamed, ok := rule.Merge.Names[name]; ok && folds {
					name = renamed
				}
				note(h.declared, name, id.Pos())
			}
		}
		if r.removed[s.name] {
			continue
		}
		for _, i := range s.file.Imports {
			if path := pathOf(i); path != rule.From && path != rule.To {
				note(h.imported, calledIn(i), i.Pos())
			}
		}
	}

	return halves, nil
}

// pathOf is the path i imports.
func pathOf(i *ast.ImportSpec) string {
	path, _ := strconv.Unquote(i.Path.Value) // the parser took it

	return path
}

// calledIn is what its file calls the package i imports.
func calledIn(i *ast.ImportSpec) string {
	if i.Name != nil {
		return i.Name.Name
	}

	return packageName(pathOf(i))
}

// within reports a place inside one of nodes.
func within(nodes []ast.Node, pos token.Pos) bool {
	return slices.ContainsFunc(nodes, func(n ast.Node) bool { return n.Pos() <= pos && pos < n.End() })
}

// settle checks a merge once every file is read, before anything is written:
// what clashes ends a run that writes, and is listed by one that reports.
func (r *run) settle(write bool) error {
	rule := r.moves.merged()
	if rule == nil {
		return nil
	}
	clashes, err := r.clashes(*rule)
	if err != nil {
		return err
	}
	if !write {
		r.report.Left = append(r.report.Left, clashes...)
		return nil
	}
	refused := make([]error, 0, len(clashes))
	for _, clash := range clashes {
		refused = append(refused, errors.New(clash.String()))
	}

	return errors.Join(refused...)
}

// mergedAlready reports a merge of this module's that is done: the folder is gone.
func (r *run) mergedAlready(rule Rule) bool {
	from, inside := r.home(rule.From)

	return inside && !exists(filepath.Join(r.dir, from))
}

// mergeFolder moves the files of the folder rule moves, one by one, beside
// those that are there, which first make room.
func (r *run) mergeFolder(rule Rule) error {
	from, _ := r.home(rule.From)
	to, _ := r.home(rule.To)
	old, home := filepath.Join(r.dir, from), filepath.Join(r.dir, to)
	for name := range r.removed {
		if err := os.Remove(name); err != nil {
			return err
		}
	}
	for _, name := range slices.Sorted(maps.Keys(rule.Merge.Files)) {
		if err := os.Rename(filepath.Join(home, name), filepath.Join(home, rule.Merge.Files[name])); err != nil {
			return err
		}
	}
	err := eachFile(old, func(name string) error {
		moved := filepath.Join(home, name)
		if err := os.MkdirAll(filepath.Dir(moved), 0o755); err != nil {
			return err
		}

		return os.Rename(filepath.Join(old, name), moved)
	})
	if err != nil {
		return err
	}

	return os.RemoveAll(old)
}

// mergeReady reports why rule cannot merge: one of the two packages is not
// there, or what it renames is not.
func (r *run) mergeReady(rule Rule) error {
	from, _ := r.home(rule.From)
	to, _ := r.home(rule.To)
	old, home := filepath.Join(r.dir, from), filepath.Join(r.dir, to)
	if !exists(home) {
		return fmt.Errorf("rule %s: %s is not there to merge into", rule.Name, to)
	}
	if !exists(old) {
		return nil // it is done
	}

	var missing []error
	for _, name := range slices.Sorted(maps.Keys(rule.Merge.Files)) {
		if !exists(filepath.Join(home, name)) {
			missing = append(missing, fmt.Errorf("rule %s: %s has no file %s", rule.Name, to, name))
		}
	}
	for _, name := range slices.Sorted(maps.Keys(rule.Merge.Names)) {
		if ast.IsExported(name) {
			missing = append(missing, fmt.Errorf("rule %s: %s is exported, others may use it", rule.Name, name))
		}
		if !r.declares(home, packageName(rule.To), name) {
			missing = append(missing, fmt.Errorf("rule %s: %s has no %s", rule.Name, to, name))
		}
	}

	return errors.Join(missing...)
}
