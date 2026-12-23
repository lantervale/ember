package ember_test

import (
	"go/ast"
	"go/parser"
	"go/token"
	"io/fs"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"
)

// cssPackage is the stylesheet language, on its way out of ui (decision 0299).
const cssPackage = "github.com/lantervale/ember/ui/css"

// cssImporters are the packages whose code may import the CSS package. The list
// only shrinks: the cut of decision 0299 ends with ui off it.
var cssImporters = []string{ //nolint:gochecknoglobals // the guarded list
	"ui", "ui/export", "ui/internal/assets", "ui/internal/chrome", "ui/internal/reftest", "ui/internal/sheettest",
	"ui/kit",
}

// tokenFree are the files of ui/css that touch no CSS token: they name neither
// Token nor Component, so they belong to the engine, not to the language. The
// list only grows, as the readers are split from what resolves and stores.
var tokenFree = []string{ //nolint:gochecknoglobals // the guarded list
	"ancestors.go", "animations.go", "boxshadow.go", "calcsizemoving.go", "cascade.go", "clipmask.go", "colourexpr.go",
	"columnwrap.go", "conditionreader.go", "containerstate.go",
	"contentvisibility.go", "controlparts.go", "counters.go", "counterstyleset.go", "decode.go",
	"default.go", "discretemoving.go", "fadesource.go", "filtertext.go", "firsts.go",
	"flexmoving.go", "fontfacerules.go", "fontmoving.go", "fontstretch.go", "fontvariations.go",
	"fontweight.go", "gapmoving.go",
	"generated.go", "gradientdraw.go", "hints.go", "individualtransforms.go", "interactivity.go",
	"interpolate.go", "keyframesrules.go", "keywords.go", "lengthfamily.go",
	"linebreak.go", "logical.go", "maskborder.go", "mediarules.go",
	"movingborders.go", "movingcolours.go", "movingoutline.go", "named.go", "opticalsizing.go",
	"pathdata.go", "pathshape.go", "properties.go", "resolveelement.go", "resolvelength.go", "resolveshadow.go",
	"rotate3d.go", "runningtransitions.go", "scripted.go", "scrollbar.go", "sheet.go", "sheetchange.go",
	"sheetof.go", "sheettext.go", "shorthandtext.go", "shorthandtext_grid.go", "sizetext.go", "spacingmoving.go",
	"specified_fonts.go", "stylecache.go", "textmoving.go",
	"textshadow.go", "tracksmoving.go", "transformlist.go", "transitionevents.go", "typedtext.go", "unmatrix.go",
	"varscache.go", "zindexmoving.go",
}

// TestOnlyTheListedPackagesImportTheCSSPackage reads every Go file of the
// module but the tests, whatever its build tags, and compares the packages that
// import ui/css with cssImporters: one more fails, as a dependency the target
// layout does not allow, and one less fails too, so the list stays the measure.
func TestOnlyTheListedPackagesImportTheCSSPackage(t *testing.T) {
	importers := map[string]bool{}
	files := token.NewFileSet()
	err := filepath.WalkDir(".", func(path string, d fs.DirEntry, err error) error {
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
		if !slices.Contains(cssImporters, pkg) {
			t.Errorf("%s imports %s, which the target layout does not allow", pkg, cssPackage)
		}
	}
	for _, pkg := range cssImporters {
		if !importers[pkg] {
			t.Errorf("%s no longer imports %s: take it off cssImporters", pkg, cssPackage)
		}
	}
}

// TestTheTokenFreeFilesOfTheCSSPackageAreListed parses every file of ui/css but
// the tests and compares those naming neither Token nor Component with
// tokenFree: a listed file that took a token up fails, as a step back, and an
// unlisted file free of them fails too, so the list stays the measure.
func TestTheTokenFreeFilesOfTheCSSPackageAreListed(t *testing.T) {
	dir := filepath.FromSlash("ui/css")
	paths, err := filepath.Glob(filepath.Join(dir, "*.go"))
	if err != nil {
		t.Fatal(err)
	}

	free := map[string]bool{}
	files := token.NewFileSet()
	for _, path := range paths {
		if strings.HasSuffix(path, "_test.go") {
			continue
		}
		f, perr := parser.ParseFile(files, path, nil, parser.SkipObjectResolution)
		if perr != nil {
			t.Fatal(perr)
		}
		if !namesAToken(f) {
			free[filepath.Base(path)] = true
		}
	}

	for name := range free {
		if !slices.Contains(tokenFree, name) {
			t.Errorf("ui/css/%s touches no token: add it to tokenFree", name)
		}
	}
	for _, name := range tokenFree {
		if !free[name] {
			t.Errorf("ui/css/%s names Token or Component again", name)
		}
	}
}

// namesAToken reports whether a file of ui/css uses the type of a CSS token or
// of a component value, by name.
func namesAToken(f *ast.File) bool {
	found := false
	ast.Inspect(f, func(n ast.Node) bool {
		if id, ok := n.(*ast.Ident); ok && (id.Name == "Token" || id.Name == "Component") {
			found = true
		}
		return !found
	})

	return found
}
