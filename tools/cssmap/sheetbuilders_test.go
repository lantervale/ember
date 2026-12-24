package main

import (
	"path/filepath"
	"slices"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/lantervale/ember/tools/cssmap/internal/cut"
)

// sheetBuilders are what a program without CSS builds its sheets with: its own
// rules (ui.Defaults), then the look it starts from.
var sheetBuilders = []string{"SheetOf", "Prepare", "agentSheet"} //nolint:gochecknoglobals // a fixed list

// builderFiles are the files of ui/css those take anything from but constants,
// which each half of the package can have its own copy of.
var builderFiles = []string{ //nolint:gochecknoglobals // the guarded list
	"agentsheets.go",
	"propertytables.go",
	"pseudo.go",
	"refusedvalue.go",
	"sheet.go",
	"sheetof.go",
	"warning.go",
}

// readsTheLookStillInText is the one declaration that calls the parser: the rules
// of the default look whose values are not typed yet are read as text. It goes
// with the last of them.
const readsTheLookStillInText = "agentPart"

func TestTheSheetsOfAProgramWithoutCSSAreBuiltWithoutTheLanguage(t *testing.T) {
	t.Parallel()
	pkg, err := cut.Load(filepath.FromSlash("../../"+folder), importPath, marks())
	require.NoError(t, err)

	reached, parsing := reachedFrom(pkg, sheetBuilders)

	var files []string
	for _, d := range reached {
		assert.False(t, d.Token, "%s, in %s, names a token", d.Name, d.File)
		if !d.Constant {
			files = append(files, d.File)
		}
	}
	slices.Sort(files)
	assert.Equal(t, builderFiles, slices.Compact(files))
	assert.Equal(t, []string{readsTheLookStillInText}, parsing, "what calls the parser")
}

// reachedFrom are the declarations of pkg that those called names need, themselves
// included, without the parser and what it needs; and the names of those that call
// the parser.
func reachedFrom(pkg *cut.Package, names []string) ([]*cut.Decl, []string) {
	var reached []*cut.Decl
	for _, d := range pkg.Decls {
		if slices.Contains(names, d.Name) {
			reached = append(reached, d)
		}
	}

	var parsing []string
	for i := 0; i < len(reached); i++ {
		for _, needed := range reached[i].Names {
			switch {
			case needed.Name == "Parse":
				parsing = append(parsing, reached[i].Name)
			case !slices.Contains(reached, needed):
				reached = append(reached, needed)
			}
		}
	}

	return reached, parsing
}
