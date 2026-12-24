package main

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/lantervale/ember/tools/cssmap/internal/cut"
)

func TestTheHalvesOfTheTestsAreTold(t *testing.T) {
	files := []cut.TestFile{
		{Name: "parse_test.go", Half: cut.OfLanguage, Tests: map[cut.Half]int{cut.OfLanguage: 3}},
		{
			Name:    "align_internal_test.go",
			Half:    cut.OfBoth,
			Tests:   map[cut.Half]int{cut.OfBoth: 2, cut.OfLanguage: 1},
			Private: []string{"ctx", "describe"},
		},
		{
			Name:    "size_internal_test.go",
			Half:    cut.OfBoth,
			Tests:   map[cut.Half]int{cut.OfBoth: 1},
			Private: []string{"ctx"},
		},
	}

	text := halvesText(files)

	assert.Contains(t, text, "| language | 1 | 3 |\n")
	assert.Contains(t, text, "| both | 2 | 4 |\n")
	assert.Contains(t, text, "| `align_internal` | 2 of 3 | `ctx`, `describe` |\n")
	assert.Contains(t, text, "| `ctx` | 2 |\n")
	assert.NotContains(t, text, "| `describe` | 1 |", "a name one file needs is in that file's row")
}
