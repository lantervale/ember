package main

import (
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/lantervale/ember/tools/cssmap/internal/cut"
)

func TestEachFileHasOneHome(t *testing.T) {
	listed := 0
	for _, names := range filesOf() {
		listed += len(strings.Fields(names))
	}

	assert.Len(t, plan().Files, listed)
}

// homes.go is true to ui/css: every file of the package has a home and none
// it places is gone. The pull request that adds, renames or removes a file of
// ui/css gives it its home here, or this fails.
func TestHomesGoIsTrueToTheFilesOfUICSS(t *testing.T) {
	pkg, err := cut.Load(filepath.Join("..", "..", folder), importPath, marks())
	require.NoError(t, err)
	study := cut.NewStudy(pkg, plan())

	assert.Empty(t, bare(study.Plan.Homeless(study.Package)), "files of ui/css homes.go does not place")
	assert.Empty(t, bare(study.Plan.Gone(study.Package)), "files homes.go places that ui/css no longer has")
}

func TestWhatHomesGoMissesIsAWarning(t *testing.T) {
	pkg := &cut.Package{Files: []cut.File{
		{Name: "align.go", Lines: 12},
		{Name: "fresh.go", Lines: 30, TokenFree: true},
	}}
	study := cut.NewStudy(pkg, &cut.Plan{
		Homes: []cut.Home{language},
		Files: map[string]cut.Home{
			"align.go": language,
			"old.go":   language,
			"older.go": language,
		},
	})

	assert.Equal(t,
		"warning: homes.go does not place: fresh\n"+
			"warning: homes.go places what is gone: old, older\n",
		warnings(study))
	assert.Contains(t, unplacedTable(study), "| `fresh` | 30 | token-free |\n")
	assert.Contains(t, filesTable(study), "| `fresh` | 30 | `unplaced` |")
	assert.NotContains(t, filesTable(study), "`old`")
}

func TestWithEachFilePlacedThereIsNoWarning(t *testing.T) {
	pkg := &cut.Package{Files: []cut.File{{Name: "align.go"}}}
	study := cut.NewStudy(pkg, &cut.Plan{
		Files: map[string]cut.Home{"align.go": language},
	})

	assert.Empty(t, warnings(study))
	assert.Equal(t, "None.\n", unplacedTable(study))
}

func TestTheTablesGoInTheirPlaces(t *testing.T) {
	text := "Before\n<!-- cssmap: sets -->\n\nold\n\n<!-- end -->\nafter\n"

	filled, err := fill(text, map[string]string{"sets": "new\n"})

	require.NoError(t, err)
	assert.Equal(t, "Before\n<!-- cssmap: sets -->\n\nnew\n\n<!-- end -->\nafter\n", filled)
}

func TestAPageWithoutThePlaceIsRefused(t *testing.T) {
	_, err := fill("nothing", map[string]string{"sets": ""})

	assert.ErrorContains(t, err, `no place for "sets"`)
}

func TestARowOfTheFilesSaysWhatStopsIt(t *testing.T) {
	target := plan()
	typeOfEngine := &cut.Decl{Name: "ctx", File: "agentsheets.go"}
	reader := &cut.Decl{
		Name:     "alignOf",
		File:     "align.go",
		Token:    true,
		Names:    []*cut.Decl{typeOfEngine},
		Internal: []string{"style"},
	}
	study := cut.NewStudy(&cut.Package{
		Files: []cut.File{{Name: "align.go", Lines: 12}},
		Decls: []*cut.Decl{reader, typeOfEngine},
	}, target)

	assert.Contains(t, filesTable(study),
		"| `align` | 12 | `css` | readers |  | → `ember/internal`: agentsheets; imports `style` |\n")
}

func TestALongListIsCutShort(t *testing.T) {
	names := strings.Fields("a b c d e f g h i j")

	assert.Equal(t, "`a`, `b`, `c`, `d`, `e`, `f`, `g`, `h` and 2 more", some(names))
}
