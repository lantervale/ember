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
	// testPages are the pages styling is tested on, which no program needs.
	testPages = "internal/testpages"
	// door is how css reaches the inside of a Document (decision 0302).
	door        = "internal/documents"
	kitFolder   = "kit"
	kitOldHome  = "ui/kit"
	sharedNames = "internal/properties"
	homesFile   = "tools/cssmap/homes.go"
	// defaultRules are html's rules, written with ui/style as a program writes its own
	// (decision 0305). They are in the engine's home for the tests inside ui, which html
	// imports, and are no part of the engine.
	defaultRules = "internal/agent"
	// usualLook makes the Documents of ember's own tests and test pages, with the sets a
	// program writes out itself. It is in the engine's home for the tests of every
	// package, and is no part of the engine.
	usualLook = "internal/usual"
	// chromeHelper compares a Document with Chrome's page of it, and sheetHelper a
	// sheet with what its values write: the helpers of the tests of ui, css and the
	// kit, in the engine's home so that every test of the module reaches them, and
	// no part of the engine.
	chromeHelper = "internal/uichrome"
	sheetHelper  = "internal/sheettest"
	// reach is what those tests and chromeHelper reach of a Document's inside: hooks
	// ui sets, which TestOnlyTheTestsAndTheirHelperReachTheDocument keeps from programs.
	reach = "internal/uitest"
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
	"cascade",
}

// languageReaches are the internal packages the language may import: the
// engine's, what CSS says of its properties by name, and blend, since a blend mode
// is a value the language names; the text HTML holds; and the door to a Document,
// which TestOnlyItsTwoSidesImportTheDoor keeps from the reader.
var languageReaches = []string{ //nolint:gochecknoglobals // the guarded list
	"outline",
	"computed",
	"values",
	"counterstyles",
	"fontfaces",
	"conditions",
	"selectors",
	"rules",
	"cascade",
	"properties",
	"blend",
	"styletext",
	"documents",
}

// sharedNamesReach are the internal packages properties may import, each of which
// the language may import itself: what both halves read of the properties by name
// is no way round the list above.
var sharedNamesReach = []string{ //nolint:gochecknoglobals // the guarded list
	"computed",
	"selectors",
	"rules",
}

// sourceFile is what the guards read of a Go file: where it is, what it imports
// of ember, both from the module's root, and whether it is marked token-free.
type sourceFile struct {
	path      string
	imports   []string
	tokenFree bool
	// program is set for a file of a package main.
	program bool
	// language is set for a file whose home is the language in homesFile, whatever
	// it names today.
	language bool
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
	for _, f := range sourceFiles(t) {
		for _, imported := range importsTheLanguageMayNot(f) {
			t.Errorf("%s: an internal package the language may not import", imported)
		}
	}
}

func TestTheSharedNamesReachNothingTheLanguageMayNot(t *testing.T) {
	for _, f := range sourceFiles(t) {
		for _, imported := range importsTheSharedNamesMayNot(f) {
			t.Errorf("%s: the language would reach it through properties", imported)
		}
	}
	for _, name := range sharedNamesReach {
		if !slices.Contains(languageReaches, name) {
			t.Errorf("properties may import %s, which the language may not", name)
		}
	}
}

func TestTheKitIsWrittenWithPublicNames(t *testing.T) {
	for _, f := range sourceFiles(t) {
		for _, imported := range importsTheKitMayNot(f) {
			t.Errorf("%s: the kit is written as a program would write it, with public names", imported)
		}
	}
}

// The tests inside package ui read CSS, so what reads it can't import ui: the
// compiler says so only while ui itself imports the reader.
func TestTheReaderDoesNotImportUI(t *testing.T) {
	for _, f := range sourceFiles(t) {
		if path.Dir(f.path) == languageOldHome && slices.Contains(f.imports, "ui") {
			t.Errorf("%s imports ui: ember/css is what imports both (decision 0302)", f.path)
		}
	}
}

func TestOnlyItsTwoSidesImportTheDoor(t *testing.T) {
	for _, f := range sourceFiles(t) {
		if opensTheDoor(f) {
			t.Errorf("%s imports %s: only ui, which sets it, and css, which opens it, do", f.path, door)
		}
	}
}

// opensTheDoor is whether f imports the door from another package than its two sides.
func opensTheDoor(f sourceFile) bool {
	sides := []string{"ui", languageFolder}

	return slices.Contains(f.imports, door) && !slices.Contains(sides, path.Dir(f.path))
}

func TestWhatTheDoorsGuardRefuses(t *testing.T) {
	cases := map[string]struct {
		path    string
		refused bool
	}{
		"ui":                 {"ui/door.go", false},
		"css":                {"css/door.go", false},
		"the reader":         {"ui/css/parse.go", true},
		"a package under ui": {"ui/export/export.go", true},
		"the kit":            {"ui/kit/button.go", true},
		"another package":    {"automation/a.go", true},
	}
	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			f := sourceImporting(t, c.path, "", door)

			if refused := opensTheDoor(f); refused != c.refused {
				t.Errorf("%s importing the door: refused is %t", c.path, refused)
			}
		})
	}
}

func TestOnlyTestsReadTheTestPages(t *testing.T) {
	for _, f := range sourceFiles(t) {
		if slices.Contains(f.imports, testPages) {
			t.Errorf("%s imports %s: a program would link the pages of the tests", f.path, testPages)
		}
	}
}

func TestOnlyTestPagesTakeTheUsualLook(t *testing.T) {
	for _, f := range sourceFiles(t) {
		if slices.Contains(f.imports, usualLook) && !ofTheTests(f.path) {
			t.Errorf("%s imports %s: a program writes its sets out (ui.Defaults)", f.path, usualLook)
		}
	}
}

// ofTheTests reports whether a file that is no test serves the tests alone.
func ofTheTests(name string) bool {
	return strings.HasPrefix(name, uiInternal) ||
		strings.HasPrefix(name, "ui/layout/gen/") ||
		strings.HasPrefix(name, chromeHelper+"/")
}

func TestOnlyTheTestsAndTheirHelperReachTheDocument(t *testing.T) {
	for _, f := range sourceFiles(t) {
		folder := path.Dir(f.path)
		if slices.Contains(f.imports, reach) && folder != "ui" && folder != chromeHelper {
			t.Errorf("%s imports %s: only ui, which sets it, and %s, for the tests, do", f.path, reach, chromeHelper)
		}
	}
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
		{"html's rules", "internal/rules/a.go", "internal/agent", true},
		{"ui/style from html's rules", "internal/agent/a.go", "ui/style", false},
		{"the usual look", "internal/rules/a.go", "internal/usual", true},
		{"ui from the usual look", "internal/usual/a.go", "ui", false},
		{"another engine package", "internal/rules/a.go", "internal/dom", false},
		{"a package below", "internal/rules/a.go", "color", false},
		{"ui from what stays in ui", "ui/internal/fonts/a.go", "ui/internal/box", false},
		{"the Chrome helper", "internal/rules/a.go", "internal/uichrome", true},
		{"ui from the Chrome helper", "internal/uichrome/a.go", "ui", false},
		{"css from the sheet helper", "internal/sheettest/a.go", "css", false},
		{"what tests reach from the Chrome helper", "internal/uichrome/a.go", "internal/uitest", false},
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
		{"dom from a token-free file whose home is the language", "ui/css/shorthandtext.go", marked, "internal/dom",
			[]string{"shorthandtext.go: dom"}},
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

func TestWhatTheSharedNamesGuardRefuses(t *testing.T) {
	cases := []struct {
		name, path, imported string
		want                 []string
	}{
		{"dom", "internal/properties/a.go", "internal/dom", []string{"a.go: internal/dom"}},
		{"ui/css", "internal/properties/a.go", "ui/css", []string{"a.go: ui/css"}},
		{"the language", "internal/properties/a.go", "css", []string{"a.go: css"}},
		{"a public package", "internal/properties/a.go", "ui/style", []string{"a.go: ui/style"}},
		{"what the language may import and it does not need", "internal/properties/a.go", "internal/values",
			[]string{"a.go: internal/values"}},
		{"a listed package", "internal/properties/a.go", "internal/rules", nil},
		{"dom from another engine package", "internal/rules/a.go", "internal/dom", nil},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			f := sourceImporting(t, c.path, "", c.imported)

			got := importsTheSharedNamesMayNot(f)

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
	folder := path.Dir(f.path)
	above := []string{defaultRules, usualLook, chromeHelper, sheetHelper}
	if !strings.HasPrefix(f.path, engineHome) || slices.Contains(above, folder) {
		return nil
	}

	var refused []string
	for _, imported := range f.imports {
		root, _, _ := strings.Cut(imported, "/")
		if slices.Contains([]string{"ui", "css", "html", "kit"}, root) || slices.Contains(above, imported) {
			refused = append(refused, imported)
		}
	}

	return refused
}

// importsTheLanguageMayNot are the internal packages a file of the language
// imports off languageReaches, each as its exception is written. A token-free
// file of ui/css is the engine's, unless its home is the language.
func importsTheLanguageMayNot(f sourceFile) []string {
	folder := path.Dir(f.path)
	enginesHalf := f.tokenFree && !f.language
	if folder != languageFolder && (folder != languageOldHome || enginesHalf) {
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

// importsTheSharedNamesMayNot are the packages of ember a file of properties
// imports off sharedNamesReach, each after the file's name.
func importsTheSharedNamesMayNot(f sourceFile) []string {
	if path.Dir(f.path) != sharedNames {
		return nil
	}

	var past []string
	for _, imported := range f.imports {
		name, engines := strings.CutPrefix(imported, engineHome)
		if !engines || !slices.Contains(sharedNamesReach, name) {
			past = append(past, exception(f, imported))
		}
	}

	return past
}

// importsTheKitMayNot are the internal packages a file of the kit imports, each
// after the file's name.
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

// sourceFiles reads every Go file of the module but the tests, whatever its
// build tags.
func sourceFiles(t *testing.T) []sourceFile {
	t.Helper()
	var sources []sourceFile
	homes := languageHomes(t)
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
		source := sourceOf(filepath.ToSlash(name), f)
		source.language = homes[source.path]
		sources = append(sources, source)

		return nil
	})
	if err != nil {
		t.Fatal(err)
	}

	return sources
}

// languageHomes are the files of ui/css whose home is the language, by their paths:
// those filesOf lists for it in homesFile.
func languageHomes(t *testing.T) map[string]bool {
	t.Helper()
	f, err := parser.ParseFile(token.NewFileSet(), homesFile, nil, 0)
	if err != nil {
		t.Fatal(err)
	}

	homes := map[string]bool{}
	ast.Inspect(f, func(n ast.Node) bool {
		declared, isFunc := n.(*ast.FuncDecl)
		if isFunc {
			return declared.Name.Name == "filesOf"
		}
		for _, name := range languageRow(n) {
			homes[languageOldHome+"/"+name+".go"] = true
		}

		return true
	})
	if len(homes) == 0 {
		t.Fatalf("%s lists no file for the language", homesFile)
	}

	return homes
}

// languageRow are the names n lists for the language, none where n is not its row.
func languageRow(n ast.Node) []string {
	row, isRow := n.(*ast.KeyValueExpr)
	if !isRow {
		return nil
	}
	home, isName := row.Key.(*ast.Ident)
	names, isText := row.Value.(*ast.BasicLit)
	if !isName || !isText || home.Name != "language" {
		return nil
	}
	list, _ := strconv.Unquote(names.Value)

	return strings.Fields(list)
}

func sourceOf(name string, f *ast.File) sourceFile {
	source := sourceFile{
		path:      name,
		tokenFree: hasTokenFreeMark(f),
		program:   f.Name.Name == "main",
	}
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

	source := sourceOf(name, f)
	source.language = languageHomes(t)[name]

	return source
}
