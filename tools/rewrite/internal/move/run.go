package move

import (
	"errors"
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"
)

// Run applies rules to the module in dir, its Go files and the Go code of
// its pages, all the rules at once, and says what changed and what it had to leave. It writes only when write is set,
// and then only once every file is ready: an error leaves the module as it
// was.
func Run(dir string, rules []Rule, write bool) (Report, error) {
	if err := mergesAlone(rules); err != nil {
		return Report{}, err
	}
	dir, err := canonical(dir)
	if err != nil {
		return Report{}, err
	}
	module, err := moduleOf(dir)
	if err != nil {
		return Report{}, err
	}
	r := &run{
		dir:     dir,
		module:  module,
		moves:   movesOf(rules),
		waiting: map[string]bool{},
		written: map[string][]byte{},
		removed: map[string]bool{},

		declared: map[[2]string]map[string]bool{},
	}
	if write {
		if err = r.ready(rules); err != nil {
			return Report{}, err
		}
	}
	files, err := candidates(dir, rules)
	if err != nil {
		return Report{}, err
	}
	builds, err := configurations(files)
	if err != nil {
		return Report{}, err
	}
	for _, file := range files {
		r.waiting[file] = true
	}
	for _, c := range builds {
		if err = r.build(c); err != nil {
			return Report{}, err
		}
	}
	if len(r.waiting) > 0 {
		unread := slices.Sorted(maps.Keys(r.waiting))
		return Report{}, fmt.Errorf("no package holds %s", strings.Join(unread, ", "))
	}
	if err = r.settle(write); err != nil {
		return Report{}, err
	}
	if err = r.pages(rules); err != nil {
		return Report{}, err
	}
	if err = r.mentions(); err != nil {
		return Report{}, err
	}
	if write {
		if err = r.write(); err != nil {
			return Report{}, err
		}
	}

	return r.sorted(), nil
}

// canonical is dir as go list writes it: whole, its links followed.
func canonical(dir string) (string, error) {
	whole, err := filepath.Abs(dir)
	if err != nil {
		return "", err
	}

	return filepath.EvalSymlinks(whole)
}

// run is a run under way.
type run struct {
	dir, module string
	moves       moves
	// waiting are the files no configuration has shown yet, and written
	// what each changed file becomes.
	waiting map[string]bool
	written map[string][]byte
	// removed are the files a merge leaves nothing in.
	removed map[string]bool
	report  Report
	// declared are the names each package declares, by its folder and name.
	declared map[[2]string]map[string]bool
}

// build rewrites the waiting files c builds.
func (r *run) build(c configuration) error {
	patterns := []string{"./..."}
	for _, rule := range r.moves.folders {
		patterns = append(patterns, rule.To)
	}
	all, err := c.list(r.dir, patterns...)
	if err != nil {
		return err
	}
	check := c.checker(all, r.moves)
	r.moves.resolve(check)
	waits := func(file string) bool { return r.waiting[file] }
	for _, id := range slices.Sorted(maps.Keys(all)) {
		p := all[id]
		if !p.whole(all) || !slices.ContainsFunc(p.files(), waits) {
			continue
		}
		pkg, wrong := check.check(p, waits)
		if wrong != nil {
			return wrong
		}
		if err = r.rewrite(check, pkg); err != nil {
			return err
		}
	}

	return nil
}

// rewrite rewrites the waiting files of pkg.
func (r *run) rewrite(check *checker, pkg *checked) error {
	for _, file := range pkg.files {
		name := check.files.Position(file.FileStart).Filename
		if !r.waiting[name] {
			continue
		}
		delete(r.waiting, name)
		source, err := os.ReadFile(name)
		if err != nil {
			return err
		}
		s := &sheet{
			run: r,
			text: text{
				tokens: check.files.File(file.FileStart),
				source: source,
			},
			all:  check.all,
			pkg:  pkg,
			file: file,
		}
		rewrite := s.rewrite
		if rule := r.moves.merged(); rule != nil {
			rewrite = func() error { return s.merge(*rule) }
		}
		if err = rewrite(); err != nil {
			return fmt.Errorf("%s: %w", name, err)
		}
	}

	return nil
}

// local is name, a file of the module, as the report writes it.
func (r *run) local(name string) string {
	path, err := filepath.Rel(r.dir, name)
	if err != nil {
		return name
	}

	return filepath.ToSlash(path)
}

func (r *run) write() error {
	for name, text := range r.written {
		mode := os.FileMode(0o644)
		if info, err := os.Stat(name); err == nil {
			mode = info.Mode().Perm()
		}
		if err := os.WriteFile(name, text, mode); err != nil {
			return err
		}
	}

	return r.moveFolders()
}

func (r *run) sorted() Report {
	slices.SortFunc(r.report.Changed, func(a, b Change) int { return strings.Compare(a.File, b.File) })
	slices.SortFunc(r.report.Left, func(a, b Left) int {
		if a.File != b.File {
			return strings.Compare(a.File, b.File)
		}
		if a.Line != b.Line {
			return a.Line - b.Line
		}

		return a.Column - b.Column
	})

	return r.report
}

// ready reports what the packages the rules move names to do not have yet:
// a module rewritten before they do would not build. A folder of the
// module itself is moved by the run, and only needs its new place free.
func (r *run) ready(rules []Rule) error {
	c := platforms()[0]
	var missing []error
	for _, rule := range rules {
		if rule.To == "" {
			continue
		}
		if _, inside := r.home(rule.From); inside && rule.wholeFolder() {
			missing = append(missing, r.folderReady(rule))
			continue
		}
		all, err := c.list(r.dir, rule.To)
		if err != nil {
			return err
		}
		pkg, err := c.checker(all, moves{}).surface(rule.To)
		if err != nil {
			missing = append(missing, fmt.Errorf("rule %s: %s: %w", rule.Name, rule.To, err))
			continue
		}
		for _, name := range slices.Sorted(maps.Values(rule.Names)) {
			if pkg.Scope().Lookup(name) == nil {
				missing = append(missing, fmt.Errorf("rule %s: %s has no %s yet", rule.Name, rule.To, name))
			}
		}
	}

	return errors.Join(missing...)
}
