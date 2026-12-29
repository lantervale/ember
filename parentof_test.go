package ember_test

import (
	"go/ast"
	"go/parser"
	"go/token"
	"io/fs"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// The engine asks what is above a node by dom.ParentOf, which answers nil at the top of a page:
// it takes no parent for the root, and is never to meet the document node of a page given
// (ui.Page). Node.Parent gives that node, so a call of it compiles, and is wrong in such a page
// alone.

// engineFolders are where the page's own tree is read.
var engineFolders = []string{"css", "internal", "ui"} //nolint:gochecknoglobals // the guarded list

// otherParents are the folders where a Parent is another's: the tree itself, the windows'
// entities, and test pages, which are programs.
var otherParents = []string{ //nolint:gochecknoglobals // the guarded list
	"internal/dom",
	"internal/wm",
	"ui/internal/pages",
}

// rightParents are how many calls of a Parent() a file has that are right, each with its reason
// beside it.
var rightParents = map[string]int{ //nolint:gochecknoglobals // the guarded list
	"css/sheettext.go": 1, // a rule's scope, no node
	"ui/handlers.go":   2, // an event, and Back, go up to the document node
	"ui/interact.go":   1, // so does the look for who hears a key
}

func TestTheEngineAsksForAParentByParentOf(t *testing.T) {
	found := map[string][]int{}
	for _, folder := range engineFolders {
		walked := filepath.WalkDir(folder, func(path string, d fs.DirEntry, err error) error {
			path = filepath.ToSlash(path)
			if err != nil {
				return err
			}
			if d.IsDir() && (d.Name() == "testdata" || slices.Contains(otherParents, path)) {
				return filepath.SkipDir
			}
			if strings.HasSuffix(path, ".go") && !strings.HasSuffix(path, "_test.go") {
				found[path] = parentCalls(t, path, nil)
			}

			return nil
		})
		if walked != nil {
			t.Fatal(walked)
		}
	}

	for path, lines := range found {
		if len(lines) != rightParents[path] {
			t.Errorf("%s calls Parent() at the lines %v, and %d are listed as right: "+
				"the engine asks dom.ParentOf(n), which is nil at the top of a page", path, lines, rightParents[path])
		}
	}
	for path := range rightParents {
		if _, read := found[path]; !read {
			t.Errorf("%s is listed and was not read", path)
		}
	}
}

// parentCalls are the lines of a Go file that call a method Parent without arguments. The file is
// read from source where that is given.
func parentCalls(t *testing.T, path string, source any) []int {
	t.Helper()
	files := token.NewFileSet()
	file, err := parser.ParseFile(files, path, source, parser.SkipObjectResolution)
	if err != nil {
		t.Fatal(err)
	}

	var lines []int
	ast.Inspect(file, func(n ast.Node) bool {
		call, isCall := n.(*ast.CallExpr)
		if !isCall || len(call.Args) > 0 {
			return true
		}
		if method, ok := call.Fun.(*ast.SelectorExpr); ok && method.Sel.Name == "Parent" {
			lines = append(lines, files.Position(method.Sel.Pos()).Line)
		}

		return true
	})

	return lines
}

func TestWhatTheParentGuardFinds(t *testing.T) {
	const source = `package a

func up(n node) {
	for p := n.Parent(); p != nil; p = p.Parent() {
	}
	_ = n.Children()[0].
		Parent()
	_ = dom.ParentOf(n)
	_ = n.Parent
	n.Parent(1)
}
`
	got := parentCalls(t, "a.go", source)

	if len(got) != 3 || got[0] != 4 || got[1] != 4 || got[2] != 7 {
		t.Errorf("the calls are at the lines %v, want 4, 4 and 7", got)
	}
}
