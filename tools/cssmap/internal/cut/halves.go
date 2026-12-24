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
	// Halves are those of its tests, in their order.
	Halves []Half
	// Language and Private are what its tests of both halves name: of the
	// language, and of what the rest keeps private.
	Language, Private []string
}

// Count is how many of its tests are of half.
func (f *TestFile) Count(half Half) int {
	count := 0
	for _, h := range f.Halves {
		if h == half {
			count++
		}
	}

	return count
}

// Half is the one t can live in.
func (s *Study) Half(t *Test) Half {
	named := s.sides(t)
	switch {
	case len(named.language) > 0 && len(named.private) > 0:
		return OfBoth
	case len(named.language) > 0:
		return OfLanguage
	case slices.ContainsFunc(t.Names, func(d *Decl) bool { return !d.Constant }):
		return OfEngine
	default:
		return OfEither
	}
}

// sides are the names a test makes the two halves meet by: those of the
// language, and those the rest keeps private.
type sides struct {
	language, private []string
}

// sides are those of t. Each half can have its own constants.
func (s *Study) sides(t *Test) sides {
	var named sides
	for _, d := range t.Names {
		switch {
		case d.Constant:
		case s.Plan.Of(d) == s.Plan.Language:
			named.language = append(named.language, d.Name)
		case !exported(d):
			named.private = append(named.private, d.Name)
		}
	}

	return named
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
	f := TestFile{Name: name}
	for i := range tests.All {
		t := &tests.All[i]
		if t.File != name {
			continue
		}
		half := s.Half(t)
		f.Halves = append(f.Halves, half)
		if half == OfBoth {
			named := s.sides(t)
			f.Language = union(f.Language, named.language)
			f.Private = union(f.Private, named.private)
		}
	}
	f.Half = halfOf(&f)

	return f
}

// halfOf is the half of f, by those of its tests.
func halfOf(f *TestFile) Half {
	switch {
	case f.Count(OfBoth) > 0:
		return OfBoth
	case f.Count(OfEngine) > 0 && f.Count(OfLanguage) > 0:
		return OfParts
	case f.Count(OfEngine) > 0:
		return OfEngine
	case f.Count(OfLanguage) > 0:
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
