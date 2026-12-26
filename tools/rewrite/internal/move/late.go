package move

import (
	"go/ast"
	"go/token"
	"go/types"
	"strconv"
	"strings"
)

// nameTheLeft gives a file's import of a package that has left its folder,
// for one of another name, the old name as an alias, so that the file type-
// checks against the package where it is now: a file written after the
// folder moved, from a branch before it. The alias has no position, which
// tells relocate it is no alias the file wrote, and the uses are renamed as
// they were when the folder moved.
func (c *checker) nameTheLeft(syntax []*ast.File) {
	for _, file := range syntax {
		for _, i := range file.Imports {
			if i.Name != nil {
				continue
			}
			from, err := strconv.Unquote(i.Path.Value)
			if err != nil {
				continue
			}
			if c.left(from) {
				i.Name = &ast.Ident{Name: packageName(from)}
			}
		}
	}
}

// left reports whether the package at importPath has left its folder for
// one of another name, which is there.
func (c *checker) left(importPath string) bool {
	to, moves := c.moves.folder(importPath)
	if !moves || packageName(to) == packageName(importPath) {
		return false
	}
	old := c.all[importPath]

	return !old.there() && c.all[to].there()
}

// aliased reports whether the file wrote i's name itself: one the checker
// gave has no position.
func aliased(i spec) bool {
	return i.Name != nil && i.Name.Pos().IsValid()
}

// surfaceForTest is surface for an importer built for the test of forTest,
// which go test builds the packages importing the tested one again for: a
// package the test imports by a path it has left, which go list no longer
// follows, is checked against that build of what both import, or its types
// would be another package's.
func (c *checker) surfaceForTest(id, forTest string) (*types.Package, error) {
	if variant := id + " [" + forTest + ".test]"; !strings.Contains(id, " [") && c.all[variant].there() {
		id = variant
	}
	if pkg := c.done[id]; pkg != nil {
		return pkg, nil
	}
	p := c.all[id]
	if to, moves := c.moves.folder(id); moves && !p.there() && c.all[to].there() {
		return c.followed(to, forTest)
	}

	return c.surfaceOf(id, p, forTest)
}

// followed type-checks the package at to, where the folder a module still
// names has gone, with the imports of a package built for the test of
// forTest, if any.
func (c *checker) followed(to, forTest string) (*types.Package, error) {
	id := to
	if forTest != "" {
		id = to + " for " + forTest
	}
	if pkg := c.done[id]; pkg != nil {
		return pkg, nil
	}

	return c.surfaceOf(id, c.all[to], forTest)
}

// written is where the import's own text begins: its name when the file
// wrote one, else its path.
func (i spec) written() token.Pos {
	if aliased(i) {
		return i.Name.Pos()
	}

	return i.Path.Pos()
}
