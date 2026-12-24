package ember_test

import (
	"go/ast"
	"go/parser"
	"go/token"
	"io/fs"
	"path"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"
)

// The interface engine's packages are in ember/internal, where css and html can
// import them (decision 0299). The compiler then lets both import every one of
// them, so these guards hold what it no longer does.

const (
	emberModule     = "github.com/lantervale/ember/"
	engineHome      = "internal/"
	uiInternal      = "ui/internal/"
	languageFolder  = "css"
	languageOldHome = "ui/css"
	kitFolder       = "kit"
	kitOldHome      = "ui/kit"
)

// enginePackages are the packages that left ui/internal: those the language
// imports, and orient, which computed imports. What ui alone uses is still there.
var enginePackages = []string{ //nolint:gochecknoglobals // the guarded list
	"outline",
	"orient",
	"computed",
	"dom",
	"values",
	"counterstyles",
	"fontfaces",
	"conditions",
	"selectors",
	"rules",
}

// languageReaches are the internal packages the language may import: the
// engine's, and blend, since a blend mode is a value the language names.
var languageReaches = []string{ //nolint:gochecknoglobals // the guarded list
	"outline",
	"computed",
	"values",
	"counterstyles",
	"fontfaces",
	"conditions",
	"selectors",
	"rules",
	"blend",
}

// languageExceptions are the files of the language that import another internal
// package, and which. The list only shrinks, and is empty at the cut.
var languageExceptions = []string{ //nolint:gochecknoglobals // the guarded list
	"clipref.go: dom",
	"compute.go: dom",
	"content.go: dom",
	"declared.go: dom",
	"inspect.go: dom",
	"measures.go: dom",
	"moving.go: dom",
	"substitute.go: dom",
}

// kitExceptions are the files of the kit that import an internal package, where
// a program could not, and which. The list only shrinks.
var kitExceptions = []string{ //nolint:gochecknoglobals // the guarded list
	"choice.go: dom",
	"icons.go: dom",
	"richtext.go: dom",
	"richtext.go: emojinames",
	"table.go: dom",
}

// sourceFile is what the guards read of a Go file: where it is, what it imports
// of ember, both from the module's root, and whether it is marked token-free.
type sourceFile struct {
	path      string
	imports   []string
	tokenFree bool
}

func TestTheEngineImportsNothingAboveIt(t *testing.T) {
	for _, f := range sourceFiles(t) {
		for _, imported := range importsAboveTheEngine(f) {
			t.Errorf("%s imports %s: the engine imports neither ui, css, html nor kit", f.path, imported)
		}
	}
}

func TestEachEnginePackageIsInTheEnginesHome(t *testing.T) {
	folders := map[string]bool{}
	for _, f := range sourceFiles(t) {
		folders[path.Dir(f.path)] = true
	}

	for _, name := range enginePackages {
		if !folders[engineHome+name] {
			t.Errorf("%s is not in %s", name, engineHome)
		}
		if folders[uiInternal+name] {
			t.Errorf("%s is back in %s", name, uiInternal)
		}
	}
}

func TestTheLanguageReachesOnlyTheListedEnginePackages(t *testing.T) {
	var found []string
	for _, f := range sourceFiles(t) {
		found = append(found, importsTheLanguageMayNot(f)...)
	}

	compareExceptions(t, "languageExceptions", found, languageExceptions)
}

func TestTheKitIsWrittenWithPublicNames(t *testing.T) {
	var found []string
	for _, f := range sourceFiles(t) {
		found = append(found, importsTheKitMayNot(f)...)
	}

	compareExceptions(t, "kitExceptions", found, kitExceptions)
}

func TestWhatTheEngineGuardRefuses(t *testing.T) {
	cases := []struct {
		name, path, imported string
		refused              bool
	}{
		{"ui", "internal/rules/a.go", "ui", true},
		{"a package under ui", "internal/rules/a.go", "ui/style", true},
		{"what stays in ui", "internal/rules/a.go", "ui/internal/fonts", true},
		{"the language", "internal/rules/a.go", "css", true},
		{"html", "internal/rules/a.go", "html", true},
		{"the kit", "internal/rules/a.go", "kit", true},
		{"another engine package", "internal/rules/a.go", "internal/dom", false},
		{"a package below", "internal/rules/a.go", "color", false},
		{"ui from what stays in ui", "ui/internal/fonts/a.go", "ui/internal/box", false},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			f := sourceImporting(t, c.path, "", c.imported)

			refused := len(importsAboveTheEngine(f)) > 0

			if refused != c.refused {
				t.Errorf("%s importing %s: refused is %t", c.path, c.imported, refused)
			}
		})
	}
}

func TestWhatTheLanguageGuardRefuses(t *testing.T) {
	const marked = tokenFreeMark + "\n"
	cases := []struct {
		name, path, mark, imported string
		want                       []string
	}{
		{"dom", "ui/css/a.go", "", "internal/dom", []string{"a.go: dom"}},
		{"dom from the language's new home", "css/a.go", "", "internal/dom", []string{"a.go: dom"}},
		{"orient", "css/a.go", "", "internal/orient", []string{"a.go: orient"}},
		{"another part of ember", "css/a.go", "", "internal/draw", []string{"a.go: draw"}},
		{"what stays in ui", "ui/css/a.go", "", "ui/internal/fonts", []string{"a.go: fonts"}},
		{"a listed package", "ui/css/a.go", "", "internal/rules", nil},
		{"a listed package from the language's new home", "css/a.go", "", "internal/rules", nil},
		{"a public package", "css/a.go", "", "ui/style", nil},
		{"dom from the engine's half of ui/css", "ui/css/a.go", marked, "internal/dom", nil},
		{"dom from ui", "ui/a.go", "", "internal/dom", nil},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			f := sourceImporting(t, c.path, c.mark, c.imported)

			got := importsTheLanguageMayNot(f)

			if !slices.Equal(got, c.want) {
				t.Errorf("%v, want %v", got, c.want)
			}
		})
	}
}

func TestWhatTheKitGuardRefuses(t *testing.T) {
	cases := []struct {
		name, path, imported string
		want                 []string
	}{
		{"dom", "ui/kit/a.go", "internal/dom", []string{"a.go: dom"}},
		{"what stays in ui", "ui/kit/a.go", "ui/internal/fonts", []string{"a.go: fonts"}},
		{"a listed engine package from the kit's new home", "kit/a.go", "internal/rules", []string{"a.go: rules"}},
		{"a public package", "kit/a.go", "ui/style", nil},
		{"dom from ui", "ui/a.go", "internal/dom", nil},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			f := sourceImporting(t, c.path, "", c.imported)

			got := importsTheKitMayNot(f)

			if !slices.Equal(got, c.want) {
				t.Errorf("%v, want %v", got, c.want)
			}
		})
	}
}

// importsAboveTheEngine are the packages a file of the engine imports and may
// not.
func importsAboveTheEngine(f sourceFile) []string {
	if !strings.HasPrefix(f.path, engineHome) {
		return nil
	}

	var above []string
	for _, imported := range f.imports {
		root, _, _ := strings.Cut(imported, "/")
		if slices.Contains([]string{"ui", "css", "html", "kit"}, root) {
			above = append(above, imported)
		}
	}

	return above
}

// importsTheLanguageMayNot are the internal packages a file of the language
// imports off languageReaches, each as its exception is written. A token-free
// file of ui/css is the engine's.
func importsTheLanguageMayNot(f sourceFile) []string {
	folder := path.Dir(f.path)
	if folder != languageFolder && (folder != languageOldHome || f.tokenFree) {
		return nil
	}

	var past []string
	for _, name := range internalImports(f) {
		if !slices.Contains(languageReaches, name) {
			past = append(past, exception(f, name))
		}
	}

	return past
}

// importsTheKitMayNot are the internal packages a file of the kit imports, each
// as its exception is written.
func importsTheKitMayNot(f sourceFile) []string {
	folder := path.Dir(f.path)
	if folder != kitFolder && folder != kitOldHome {
		return nil
	}

	var past []string
	for _, name := range internalImports(f) {
		past = append(past, exception(f, name))
	}

	return past
}

// internalImports are the internal packages a file imports, by their names
// without the folder that holds them.
func internalImports(f sourceFile) []string {
	var names []string
	for _, imported := range f.imports {
		if name, engines := strings.CutPrefix(imported, engineHome); engines {
			names = append(names, name)
		}
		if name, uis := strings.CutPrefix(imported, uiInternal); uis {
			names = append(names, name)
		}
	}

	return names
}

func exception(f sourceFile, imported string) string {
	return path.Base(f.path) + ": " + imported
}

// compareExceptions fails for an import that is not listed, and for a listed one
// that is gone, so that the list stays the measure.
func compareExceptions(t *testing.T, list string, found, listed []string) {
	t.Helper()
	for _, one := range found {
		if !slices.Contains(listed, one) {
			t.Errorf("%s: an internal package this file may not import", one)
		}
	}
	for _, one := range listed {
		if !slices.Contains(found, one) {
			t.Errorf("%s: no longer imported, take it off %s", one, list)
		}
	}
}

// sourceFiles reads every Go file of the module but the tests, whatever its
// build tags.
func sourceFiles(t *testing.T) []sourceFile {
	t.Helper()
	var sources []sourceFile
	files := token.NewFileSet()
	err := filepath.WalkDir(".", func(name string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() && name != "." && (strings.HasPrefix(d.Name(), ".") || d.Name() == "testdata") {
			return filepath.SkipDir
		}
		if d.IsDir() || !strings.HasSuffix(name, ".go") || strings.HasSuffix(name, "_test.go") {
			return nil
		}

		f, err := parser.ParseFile(files, name, nil, parser.ImportsOnly|parser.ParseComments)
		if err != nil {
			return err
		}
		sources = append(sources, sourceOf(filepath.ToSlash(name), f))

		return nil
	})
	if err != nil {
		t.Fatal(err)
	}

	return sources
}

func sourceOf(name string, f *ast.File) sourceFile {
	source := sourceFile{path: name, tokenFree: hasTokenFreeMark(f)}
	for _, spec := range f.Imports {
		imported, _ := strconv.Unquote(spec.Path.Value)
		if rest, ours := strings.CutPrefix(imported, emberModule); ours {
			source.imports = append(source.imports, rest)
		}
	}

	return source
}

// sourceImporting is a made-up file at name that imports one package of ember.
func sourceImporting(t *testing.T, name, mark, imported string) sourceFile {
	t.Helper()
	text := mark + "package a\n\nimport _ " + strconv.Quote(emberModule+imported) + "\n"
	f, err := parser.ParseFile(token.NewFileSet(), name, text, parser.ImportsOnly|parser.ParseComments)
	if err != nil {
		t.Fatal(err)
	}

	return sourceOf(name, f)
}
