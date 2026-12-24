package cut

import (
	"go/ast"
	"slices"
	"strings"
)

// Half is where a test can live once the language is a package apart: that one
// imports the rest, and nothing of the rest can import it.
type Half string

// The halves of the tests.
const (
	// OfEither names neither the language nor the rest.
	OfEither Half = "either"
	// OfEngine names the rest alone.
	OfEngine Half = "engine"
	// OfLanguage names the language, and nothing the rest keeps private.
	OfLanguage Half = "language"
	// OfBoth names the language and what the rest keeps private: no package can
	// see both.
	OfBoth Half = "both"
	// OfParts is a file whose tests are each of one half, but not all of one.
	OfParts Half = "parts"
)

// TestFile is a test file held against the halves of its tests.
type TestFile struct {
	Name string
	Half Half
	// Tests counts its tests by half.
	Tests map[Half]int
	// Language and Private are what its tests of both halves name: of the
	// language, and of what the rest keeps private.
	Language, Private []string
}

// Count is how many tests f holds.
func (f *TestFile) Count() int {
	count := 0
	for _, n := range f.Tests {
		count += n
	}

	return count
}

// Half is the one t can live in.
func (s *Study) Half(t *Test) Half {
	language, private := s.sides(t)
	switch {
	case len(language) > 0 && len(private) > 0:
		return OfBoth
	case len(language) > 0:
		return OfLanguage
	case slices.ContainsFunc(t.Names, func(d *Decl) bool { return !d.Constant }):
		return OfEngine
	default:
		return OfEither
	}
}

// sides are what t names of the language, and what it names that the rest keeps
// private. Each half can have its own constants.
func (s *Study) sides(t *Test) (language, private []string) {
	for _, d := range t.Names {
		switch {
		case d.Constant:
		case s.Plan.Of(d) == s.Plan.Language:
			language = append(language, d.Name)
		case !exported(d):
			private = append(private, d.Name)
		}
	}

	return language, private
}

// exported reports whether another package can name d.
func exported(d *Decl) bool {
	for part := range strings.SplitSeq(d.Name, ".") {
		if !ast.IsExported(part) {
			return false
		}
	}

	return true
}

// TestFiles are the test files of tests, each with its half.
func (s *Study) TestFiles(tests *Tests) []TestFile {
	files := make([]TestFile, len(tests.Files))
	for i, name := range tests.Files {
		files[i] = s.testFile(name, tests)
	}

	return files
}

func (s *Study) testFile(name string, tests *Tests) TestFile {
	f := TestFile{Name: name, Tests: map[Half]int{}}
	for i := range tests.All {
		t := &tests.All[i]
		if t.File != name {
			continue
		}
		half := s.Half(t)
		f.Tests[half]++
		if half == OfBoth {
			language, private := s.sides(t)
			f.Language = union(f.Language, language)
			f.Private = union(f.Private, private)
		}
	}
	f.Half = halfOf(f.Tests)

	return f
}

// halfOf is the half of a file with these tests.
func halfOf(tests map[Half]int) Half {
	switch {
	case tests[OfBoth] > 0:
		return OfBoth
	case tests[OfEngine] > 0 && tests[OfLanguage] > 0:
		return OfParts
	case tests[OfEngine] > 0:
		return OfEngine
	case tests[OfLanguage] > 0:
		return OfLanguage
	default:
		return OfEither
	}
}

func union(names, more []string) []string {
	for _, name := range more {
		if !slices.Contains(names, name) {
			names = append(names, name)
		}
	}

	return names
}
