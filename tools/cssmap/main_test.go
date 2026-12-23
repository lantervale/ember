package main

import (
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
	typeOfEngine := &cut.Decl{Name: "ctx", File: "compute.go"}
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
		"| `align` | 12 | `css` | readers |  | → `ui/internal`: compute; imports `style` |\n")
}

func TestALongListIsCutShort(t *testing.T) {
	names := strings.Fields("a b c d e f g h i j")

	assert.Equal(t, "`a`, `b`, `c`, `d`, `e`, `f`, `g`, `h` and 2 more", some(names))
}
