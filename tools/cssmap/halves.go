package main

import (
	"cmp"
	"fmt"
	"io"
	"path/filepath"
	"slices"
	"strconv"
	"strings"

	"github.com/lantervale/ember/tools/cssmap/internal/cut"
)

// halvesTold are the halves in the order they are printed, and what is said of
// each.
var halvesTold = []struct { //nolint:gochecknoglobals // a table
	half cut.Half
	says string
}{
	{cut.OfLanguage, "The language's: they name it, and nothing the engine keeps private"},
	{cut.OfEngine, "The engine's: they name nothing of the language"},
	{cut.OfParts, "To cut in two: each test is of one half, the file holds both kinds"},
	{cut.OfEither, "Of neither: they name neither, or hold no test"},
	{cut.OfBoth, "Of both: a test names the language and what the engine keeps private"},
}

func printHalves(s *cut.Study, out, complaints io.Writer) error {
	tests, err := cut.LoadTests(filepath.FromSlash(folder), importPath, s.Package)
	if err != nil {
		return err
	}
	if tests.Unread > 0 {
		_, err = fmt.Fprintf(complaints, "warning: the type checker refused %d things of the tests\n", tests.Unread)
		if err != nil {
			return err
		}
	}

	_, err = io.WriteString(out, halvesText(s.TestFiles(tests)))

	return err
}

func halvesText(files []cut.TestFile) string {
	counts := table("Half", "Files", "Tests")
	lists := &strings.Builder{}
	for _, told := range halvesTold {
		of := slices.DeleteFunc(slices.Clone(files), func(f cut.TestFile) bool { return f.Half != told.half })
		tests := 0
		for i := range of {
			tests += len(of[i].Halves)
		}
		row(counts, string(told.half), strconv.Itoa(len(of)), strconv.Itoa(tests))

		fmt.Fprintf(lists, "\n### %s\n\n", told.says)
		if told.half == cut.OfBoth {
			lists.WriteString(namedTable(of) + "\n" + bothTable(of))
			continue
		}
		lists.WriteString(code(testNames(of)) + "\n")
	}

	return counts.String() + lists.String()
}

func testNames(files []cut.TestFile) []string {
	names := make([]string, len(files))
	for i := range files {
		names[i] = strings.TrimSuffix(files[i].Name, "_test.go")
	}

	return names
}

// namedTable are the private names of the engine, by how many files need each.
func namedTable(files []cut.TestFile) string {
	needs := map[string]int{}
	for i := range files {
		for _, name := range files[i].Private {
			needs[name]++
		}
	}
	names := make([]string, 0, len(needs))
	for name := range needs {
		names = append(names, name)
	}
	slices.SortFunc(names, func(a, b string) int {
		return cmp.Or(cmp.Compare(needs[b], needs[a]), strings.Compare(a, b))
	})

	b := table("Private name", "Files that need it")
	for _, name := range names {
		if needs[name] > 1 {
			row(b, "`"+name+"`", strconv.Itoa(needs[name]))
		}
	}

	return b.String()
}

func bothTable(files []cut.TestFile) string {
	b := table("File", "Tests of both", "What they name of the engine")
	for i := range files {
		f := &files[i]
		tests := fmt.Sprintf("%d of %d", f.Count(cut.OfBoth), len(f.Halves))
		row(b, "`"+strings.TrimSuffix(f.Name, "_test.go")+"`", tests, some(f.Private))
	}

	return b.String()
}
