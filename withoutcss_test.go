package ember_test

import (
	"go/ast"
	"go/parser"
	"go/token"
	"io/fs"
	"os/exec"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"
)

// cssPackage is the stylesheet language, in its own package since the cut of
// decision 0299.
const cssPackage = "github.com/lantervale/ember/css"

// htmlPackage is HTML's elements and their default look.
const htmlPackage = "github.com/lantervale/ember/html"

// uiImporters are the packages under ui whose code may import the CSS package:
// what writes a Document out as a page
// or shows one, the reference tests and the test pages' own package. ui itself is
// off it since the cut (decision 0299), and the list only shrinks.
var uiImporters = []string{ //nolint:gochecknoglobals // the guarded list
	"ui/export", "ui/internal/pages", "ui/internal/reftest", "ui/web",
}

// testPagesFolder holds the pages styling is tested on, each a program of its own
// that writes its style as CSS text.
const testPagesFolder = "ui/internal/pages/"

// tokenFreeMark is the line, above its package clause, of a file of css that
// touches no CSS token: it names neither Token nor Component, so it belongs to
// the engine, not to the language. Each file carries its own mark, so that two
// pull requests freeing two files change nothing in common.
const tokenFreeMark = "//ember:token-free"

// TestOnlyTheListedPackagesImportTheCSSPackage reads every Go file under ui but
// the tests, whatever its build tags, and compares the packages that import the
// CSS package with uiImporters: one more fails, as a dependency the cut does not
// allow back, and one less fails too, so the list stays the measure. The test
// pages are programs, each allowed.
func TestOnlyTheListedPackagesImportTheCSSPackage(t *testing.T) {
	importers := map[string]bool{}
	files := token.NewFileSet()
	err := filepath.WalkDir("ui", func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() && path != "." && (strings.HasPrefix(d.Name(), ".") || d.Name() == "testdata") {
			return filepath.SkipDir
		}
		if d.IsDir() || !strings.HasSuffix(path, ".go") || strings.HasSuffix(path, "_test.go") {
			return nil
		}
		f, err := parser.ParseFile(files, path, nil, parser.ImportsOnly)
		if err != nil {
			return err
		}
		for _, imp := range f.Imports {
			if p, _ := strconv.Unquote(imp.Path.Value); p == cssPackage {
				importers[filepath.ToSlash(filepath.Dir(path))] = true
			}
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}

	for pkg := range importers {
		if !slices.Contains(uiImporters, pkg) && !strings.HasPrefix(pkg, testPagesFolder) {
			t.Errorf("%s imports %s, which the cut of decision 0299 does not allow back", pkg, cssPackage)
		}
	}
	for _, pkg := range uiImporters {
		if !importers[pkg] {
			t.Errorf("%s no longer imports %s: take it off uiImporters", pkg, cssPackage)
		}
	}
}

// TestTheKitLinksNoCSSAndNoHTML asks go list for all that the kit is built from. ui/export,
// which writes a Document as text, and the tests' usual look show that it sees each package.
func TestTheKitLinksNoCSSAndNoHTML(t *testing.T) {
	cases := []struct {
		folder, linked string
		links          bool
	}{
		{"./kit", cssPackage, false},
		{"./kit", htmlPackage, false},
		{"./examples/61-first-screen", cssPackage, false},
		{"./examples/62-style-by-example", cssPackage, false},
		{"./ui/export", cssPackage, true},
		{"./internal/usual", htmlPackage, true},
	}
	for _, c := range cases {
		out, err := exec.Command("go", "list", "-deps", c.folder).CombinedOutput()
		if err != nil {
			t.Fatalf("go list -deps %s: %v\n%s", c.folder, err, out)
		}

		built := strings.Fields(string(out))
		if got := slices.Contains(built, c.linked); got != c.links {
			t.Errorf("%s links %s: %v, want %v", c.folder, c.linked, got, c.links)
		}
	}
}

// TestTheTokenFreeFilesOfTheCSSPackageAreMarked parses every file of css but
// the tests: a marked file that took a token up fails, as a step back, and one
// free of them without the mark fails too, so the marks stay the measure.
func TestTheTokenFreeFilesOfTheCSSPackageAreMarked(t *testing.T) {
	paths, err := filepath.Glob(filepath.FromSlash("css/*.go"))
	if err != nil {
		t.Fatal(err)
	}

	read := 0
	files := token.NewFileSet()
	for _, path := range paths {
		if strings.HasSuffix(path, "_test.go") {
			continue
		}
		f, perr := parser.ParseFile(files, path, nil, parser.ParseComments|parser.SkipObjectResolution)
		if perr != nil {
			t.Fatal(perr)
		}
		read++
		if fault := markFault(f); fault != "" {
			t.Errorf("%s %s", filepath.ToSlash(path), fault)
		}
	}
	if read == 0 {
		t.Error("css has no file to read: move this guard with it")
	}
}

func TestAMarkIsHeldToWhatTheFileNames(t *testing.T) {
	const marked = tokenFreeMark + "\npackage css\n"
	cases := []struct{ name, source, fault string }{
		{"marked and free", marked + "type a int\n", ""},
		{"not marked, with a token", "package css\ntype a Token\n", ""},
		{"marked, with a token", marked + "type a Token\n", "names Token or Component again"},
		{"marked, with the token of a component", marked + "var a = b.Token\n", "names Token or Component again"},
		{"marked, calling a method named Token", marked + "var a, _ = decoder.Token()\n", ""},
		{"marked, with a token given to such a method", marked + "var a = b.Token(Token{})\n",
			"names Token or Component again"},
		{"marked, with a component", marked + "var a []Component\n", "names Token or Component again"},
		{"free, not marked", "package css\ntype a int\n", "touches no token: put " + tokenFreeMark},
		{"the mark under the clause", "package css\n\n" + tokenFreeMark + "\ntype a int\n", "touches no token"},
		{"marked under other words", "// Package css is CSS.\n//\n" + marked, ""},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			f, err := parser.ParseFile(token.NewFileSet(), "a.go", c.source, parser.ParseComments)
			if err != nil {
				t.Fatal(err)
			}

			fault := markFault(f)

			if (fault == "") != (c.fault == "") || !strings.Contains(fault, c.fault) {
				t.Errorf("%q, want %q", fault, c.fault)
			}
		})
	}
}

// markFault is what is wrong with the mark of a file of css, or with its
// absence, "" when it says what the file is.
func markFault(f *ast.File) string {
	marked := hasTokenFreeMark(f)
	reads := namesAToken(f)
	switch {
	case marked && reads:
		return "names Token or Component again"
	case !marked && !reads:
		return "touches no token: put " + tokenFreeMark + " on the line above its package clause"
	}

	return ""
}

func hasTokenFreeMark(f *ast.File) bool {
	if f.Doc == nil {
		return false
	}

	return slices.ContainsFunc(f.Doc.List, func(c *ast.Comment) bool { return c.Text == tokenFreeMark })
}

// namesAToken reports whether a file of css uses the type of a CSS token or
// of a component value, by name. A method called Token is another's, as
// encoding/xml's Decoder.Token.
func namesAToken(f *ast.File) bool {
	found := false
	methods := map[*ast.Ident]bool{}
	ast.Inspect(f, func(n ast.Node) bool {
		if method := calledMethod(n); method != nil {
			methods[method] = true
		}

		id, isName := n.(*ast.Ident)
		if isName && !methods[id] && (id.Name == "Token" || id.Name == "Component") {
			found = true
		}

		return !found
	})

	return found
}

// calledMethod is the name n calls on a value or a package, nil where n is no such
// call.
func calledMethod(n ast.Node) *ast.Ident {
	call, isCall := n.(*ast.CallExpr)
	if !isCall {
		return nil
	}
	on, isSelector := call.Fun.(*ast.SelectorExpr)
	if !isSelector {
		return nil
	}

	return on.Sel
}
