package ember_test

import (
	"go/ast"
	"go/parser"
	"go/token"
	"io/fs"
	"path"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// looksGivenElsewhere are the files whose calls of ui.NewDocument do not show the sets
// they give (ui.Defaults), each with why.
var looksGivenElsewhere = map[string]string{ //nolint:gochecknoglobals // the guarded list
	"internal/usual/usual.go":   "makes the Documents of the tests",
	"ui/toldwarnings_test.go":   "tests what a Document of no look prints",
	"ui/usual_internal_test.go": "makes those of the tests inside ui",
	"kit/buttonstyle_test.go":   "tests that the theme alone is no look",
	"kit/document.go":           "it gives the sets itself, before the program's options",
	"kit/filedialog.go":         "the sets are in the style of its window",
	"tools/tileset/tool.go":     "the sets are in the style its windows share",
	"ui/defaults_test.go":       "tests the look of a Document given no set",
	"html/defaults_test.go":     "gives its Documents several sets",
}

// A Document that names no set draws every element as a line of text (decision 0305),
// which nothing of ember's own means to.
func TestEveryDocumentIsGivenItsLook(t *testing.T) {
	t.Parallel()
	hidden := map[string]bool{}

	for name, lines := range callsShowingNoSet(t) {
		hidden[name] = true
		assert.Contains(t, looksGivenElsewhere, name,
			"lines %v make a Document with no set: usual.Document in a test, ui.Defaults in a program", lines)
	}

	for name := range looksGivenElsewhere {
		assert.True(t, hidden[name], "%s shows its sets now: take it off the list", name)
	}
}

func TestWhatShowsASet(t *testing.T) {
	t.Parallel()
	cases := map[string]struct {
		folder, call string
		missing      bool
	}{
		"no option":                  {"gpu", "ui.NewDocument()", true},
		"options without a set":      {"gpu", "ui.NewDocument(kit.Theme(), css.CSS(page))", true},
		"a set":                      {"gpu", "ui.NewDocument(ui.Defaults(html.Defaults()), kit.Theme())", false},
		"the tests' own":             {"gpu", "usual.Document()", false},
		"inside ui":                  {"ui", "NewDocument()", true},
		"inside ui, a set":           {"ui", "NewDocument(Defaults(agent.Defaults()))", false},
		"another package's Document": {"gpu", "NewDocument()", false},
	}

	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			files := token.NewFileSet()
			file, err := parser.ParseFile(files, "a.go", "package a\n\nvar d = "+c.call, 0)
			require.NoError(t, err)

			lines := linesShowingNoSet(files, file, c.folder)

			assert.Equal(t, c.missing, len(lines) > 0)
		})
	}
}

// callsShowingNoSet are the lines of each Go file, tests included, that make a Document
// and show no set.
func callsShowingNoSet(t *testing.T) map[string][]int {
	t.Helper()
	calls := map[string][]int{}
	files := token.NewFileSet()

	err := filepath.WalkDir(".", func(name string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() && name != "." && (strings.HasPrefix(d.Name(), ".") || d.Name() == "testdata") {
			return filepath.SkipDir
		}
		if d.IsDir() || !strings.HasSuffix(name, ".go") {
			return nil
		}

		file, err := parser.ParseFile(files, name, nil, 0)
		if err != nil {
			return err
		}

		slashed := filepath.ToSlash(name)
		lines := linesShowingNoSet(files, file, path.Dir(slashed))
		if len(lines) > 0 {
			calls[slashed] = lines
		}

		return nil
	})
	require.NoError(t, err)

	return calls
}

// linesShowingNoSet are the lines of a file of folder that make a Document and show no
// set among its options.
func linesShowingNoSet(files *token.FileSet, file *ast.File, folder string) []int {
	var lines []int
	ast.Inspect(file, func(n ast.Node) bool {
		call, isCall := n.(*ast.CallExpr)
		if isCall && namesOfUI(call.Fun, "NewDocument", folder) && !showsASet(call, folder) {
			lines = append(lines, files.Position(call.Pos()).Line)
		}

		return true
	})

	return lines
}

// showsASet reports whether an option of call is ui.Defaults.
func showsASet(call *ast.CallExpr, folder string) bool {
	shown := false
	for _, option := range call.Args {
		ast.Inspect(option, func(n ast.Node) bool {
			inner, isCall := n.(*ast.CallExpr)
			shown = shown || isCall && namesOfUI(inner.Fun, "Defaults", folder)

			return !shown
		})
	}

	return shown
}

// namesOfUI reports whether called is ui's name, written ui.name or, in ui's own folder,
// name alone.
func namesOfUI(called ast.Expr, name, folder string) bool {
	switch called := called.(type) {
	case *ast.SelectorExpr:
		pkg, named := called.X.(*ast.Ident)

		return named && pkg.Name == "ui" && called.Sel.Name == name
	case *ast.Ident:
		return folder == "ui" && called.Name == name
	}

	return false
}
