// Cssmap measures what stops each file of ui/css from moving to the package
// decision 0299 gives it, and writes the tables of
// docs/design/ui-css-map.md.
//
//	go run ./tools/cssmap [-w] [-users light=../light]
//
// It is run from ember's folder. Without -w it prints the page. With it,
// it is doc-writer's to run: a pull request never carries the page.
//
//	go run ./tools/cssmap -tests
//
// prints instead which half of the package each test file belongs to: the
// language's, the engine's, or both.
//
//	go run ./tools/cssmap -contract
//
// prints instead what the language takes of the engine: the names of
// decision 0301's contract, and those that must reach zero before the cut.
package main

import (
	"flag"
	"fmt"
	"io"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/lantervale/ember/tools/cssmap/internal/cut"
)

const (
	folder     = "ui/css"
	importPath = "github.com/lantervale/ember/ui/css"
	enginePath = "github.com/lantervale/ember/internal/cascade"
	page       = "docs/design/ui-css-map.md"
)

func main() {
	if err := run(os.Args[1:], os.Stdout, os.Stderr); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func run(args []string, out, complaints io.Writer) error {
	flags := flag.NewFlagSet("cssmap", flag.ContinueOnError)
	write := flags.Bool("w", false, "write the page; without it, print it")
	others := flags.String("users", "", "other modules that use ui/css, as name=folder, apart by commas")
	halves := flags.Bool("tests", false, "print which half of the package each test file belongs to, and nothing else")
	border := flags.Bool("contract", false, "print what the language takes of the engine, the contract apart")
	if err := flags.Parse(args); err != nil {
		return err
	}

	study, err := measure()
	if err != nil {
		return err
	}
	if _, err = io.WriteString(complaints, warnings(study)); err != nil {
		return err
	}
	if *halves {
		return printHalves(study, out, complaints)
	}
	if *border {
		_, err = io.WriteString(out, contractTable(study))

		return err
	}

	users, err := usersOf(*others)
	if err != nil {
		return err
	}

	text, err := os.ReadFile(filepath.FromSlash(page))
	if err != nil {
		return err
	}
	filled, err := fill(string(text), tables(study, users))
	if err != nil {
		return err
	}

	if *write {
		return os.WriteFile(filepath.FromSlash(page), []byte(filled), 0o600) //nolint:gosec // the page is a constant path
	}
	_, err = io.WriteString(out, filled)

	return err
}

func measure() (*cut.Study, error) {
	pkg, err := cut.Load(filepath.FromSlash(folder), importPath, marks())
	if err != nil {
		return nil, err
	}

	return cut.NewStudy(pkg, plan()), nil
}

// warnings are a line on the files homes.go does not place and one on
// those it places that are gone, "" when it is true to the package.
func warnings(s *cut.Study) string {
	var lines strings.Builder
	if unplaced := s.Plan.Homeless(s.Package); len(unplaced) > 0 {
		lines.WriteString("warning: homes.go does not place: " + strings.Join(bare(unplaced), ", ") + "\n")
	}
	if gone := s.Plan.Gone(s.Package); len(gone) > 0 {
		lines.WriteString("warning: homes.go places what is gone: " + strings.Join(bare(gone), ", ") + "\n")
	}

	return lines.String()
}

// usersOf are the users in ember and in others, given as name=folder.
func usersOf(others string) (map[string][]string, error) {
	users, err := cut.Users(".", "", importPath)
	if err != nil || others == "" {
		return users, err
	}

	for other := range strings.SplitSeq(others, ",") {
		name, dir, ok := strings.Cut(other, "=")
		if !ok {
			return nil, fmt.Errorf("%q is not name=folder", other)
		}
		more, wrong := cut.Users(dir, name, importPath)
		if wrong != nil {
			return nil, wrong
		}
		for exported, by := range more {
			users[exported] = append(users[exported], by...)
		}
	}

	return users, nil
}

// fill puts each table between the marks of its name in text.
func fill(text string, tables map[string]string) (string, error) {
	for _, name := range slices.Sorted(maps.Keys(tables)) {
		start := "<!-- cssmap: " + name + " -->\n"
		end := "<!-- end -->"
		before, rest, ok := strings.Cut(text, start)
		if !ok {
			return "", fmt.Errorf("the page has no place for %q", name)
		}
		_, after, ok := strings.Cut(rest, end)
		if !ok {
			return "", fmt.Errorf("the place for %q does not end", name)
		}
		text = before + start + "\n" + tables[name] + "\n" + end + after
	}

	return text, nil
}
