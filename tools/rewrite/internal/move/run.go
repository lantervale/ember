package move

import (
	"errors"
	"fmt"
	"go/token"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"
)

// Run applies rules to the module in dir, all of them at once, and says
// what changed and what it had to leave. It writes only when write is set,
// and then only once every file is ready: an error leaves the module as it
// was.
func Run(dir string, rules []Rule, write bool) (Report, error) {
	dir, err := canonical(dir)
	if err != nil {
		return Report{}, err
	}
	if write {
		if err = ready(dir, rules); err != nil {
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

	r := &run{
		dir:     dir,
		moves:   movesOf(rules),
		waiting: map[string]bool{},
		written: map[string][]byte{},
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
	dir   string
	moves moves
	// waiting are the files no configuration has shown yet, and written
	// what each changed file becomes.
	waiting map[string]bool
	written map[string][]byte
	report  Report
}

// build rewrites the waiting files c builds.
func (r *run) build(c configuration) error {
	all, err := c.list(r.dir, "./...")
	if err != nil {
		return err
	}
	check := c.checker(all)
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
			run:    r,
			tokens: check.files.File(file.FileStart),
			all:    check.all,
			pkg:    pkg,
			file:   file,
			source: source,
		}
		if err = s.rewrite(); err != nil {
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

func (r *run) leave(at token.Position, name, why string) {
	left := Left{
		File:   r.local(at.Filename),
		Line:   at.Line,
		Column: at.Column,
		Name:   name,
		Why:    why,
	}
	r.report.Left = append(r.report.Left, left)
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

	return nil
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
// a module rewritten before they do would not build.
func ready(dir string, rules []Rule) error {
	c := platforms()[0]
	var missing []error
	for _, rule := range rules {
		all, err := c.list(dir, rule.To)
		if err != nil {
			return err
		}
		pkg, err := c.checker(all).surface(rule.To)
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
