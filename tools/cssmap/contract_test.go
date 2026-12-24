package main

import (
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/lantervale/ember/tools/cssmap/internal/cut"
)

// A name joins the contract only with its record: decision 0301 says how many
// names the contract is and names each, a method after its type.
func TestTheContractIsTheRecords(t *testing.T) {
	records, err := filepath.Glob(filepath.FromSlash("../../docs/99-decisions/0301-*.md"))
	require.NoError(t, err)
	require.Len(t, records, 1, "decision 0301, the contract's record")
	text, err := os.ReadFile(records[0])
	require.NoError(t, err)
	record := string(text)

	counted := regexp.MustCompile(`The contract is these (\d+) names`).FindStringSubmatch(record)
	require.NotNil(t, counted, "the record says how many names the contract is")
	assert.Equal(t, counted[1], strconv.Itoa(len(contract())), "as many names as the record says")

	for _, name := range contract() {
		for part := range strings.SplitSeq(name, ".") {
			assert.Contains(t, record, "`"+part+"`", "%s is not in the record", name)
		}
	}
}

func TestTheContractListsEachNameOnce(t *testing.T) {
	seen := map[string]bool{}
	for _, name := range contract() {
		assert.False(t, seen[name], "%s twice", name)
		seen[name] = true
	}
}

func TestWhatTheLanguageTakesIsToldApartFromTheContract(t *testing.T) {
	question := &cut.Decl{Name: "elementRead", File: "elementread.go"}
	table := &cut.Decl{Name: "shorthands", File: "propertytables.go"}
	word := &cut.Decl{Name: "spaceSRGB", File: "colors.go", Constant: true}
	reader := &cut.Decl{
		Name:  "readWidth",
		File:  "readwidth.go",
		Token: true,
		Names: []*cut.Decl{question, table, word},
	}
	writer := &cut.Decl{
		Name:  "widthText",
		File:  "widthtext.go",
		Token: true,
		Names: []*cut.Decl{table},
	}
	study := cut.NewStudy(&cut.Package{
		Decls: []*cut.Decl{question, table, word, reader, writer},
	}, &cut.Plan{
		Files: map[string]cut.Home{
			"elementread.go":    engine,
			"propertytables.go": engine,
			"colors.go":         engine,
			"readwidth.go":      language,
			"widthtext.go":      language,
		},
		Language: language,
	})

	agreed, rest := takenOfEngine(study, []string{"elementRead", "imageWriterPlug"})

	assert.Equal(t, []taken{{Name: "elementRead", File: "elementread.go", Uses: 1}}, agreed)
	assert.Equal(t, []taken{{Name: "shorthands", File: "propertytables.go", Uses: 2}}, rest)

	text := contractText(study, []string{"elementRead", "imageWriterPlug"})

	assert.Contains(t, text, "| The contract of 0301 | 1 | 1 | `elementRead` |\n")
	assert.Contains(t, text, "| **To reach zero before the cut** | 1 | 2 | `shorthands` |\n")
	assert.Contains(t, text, "Constants are left out, as in the crossings table: 1, named 1 times.\n")
	assert.Contains(t, text, "`propertytables`: `shorthands` (2)")
	assert.Contains(t, text, "Of the contract, declared nowhere in `ui/css` today: `imageWriterPlug`.")
}

func TestWithNothingLeftTheTableSaysSo(t *testing.T) {
	question := &cut.Decl{Name: "elementRead", File: "elementread.go"}
	reader := &cut.Decl{Name: "readWidth", File: "readwidth.go", Token: true, Names: []*cut.Decl{question}}
	study := cut.NewStudy(&cut.Package{Decls: []*cut.Decl{question, reader}}, &cut.Plan{
		Files:    map[string]cut.Home{"elementread.go": engine, "readwidth.go": language},
		Language: language,
	})

	text := contractText(study, []string{"elementRead"})

	assert.Contains(t, text, "| **To reach zero before the cut** | 0 | 0 |  |\n")
	assert.True(t, strings.HasSuffix(text, "Nothing is left to move.\n"), text)
}

// A file the plan does not place is counted beside the two rows, as its names
// are in neither: a count of 0 to move is only as true as the homes are whole.
func TestTheUnplacedFilesAreCountedBesideTheColumns(t *testing.T) {
	question := &cut.Decl{Name: "elementRead", File: "elementread.go"}
	reader := &cut.Decl{Name: "readWidth", File: "readwidth.go", Token: true, Names: []*cut.Decl{question}}
	pkg := &cut.Package{
		Files: []cut.File{{Name: "elementread.go"}, {Name: "readwidth.go"}, {Name: "fresh.go"}, {Name: "newer.go"}},
		Decls: []*cut.Decl{question, reader},
	}
	study := cut.NewStudy(pkg, &cut.Plan{
		Files:    map[string]cut.Home{"elementread.go": engine, "readwidth.go": language},
		Language: language,
	})

	text := contractText(study, []string{"elementRead"})

	assert.Contains(t, text, "| Files homes.go does not place, left out of both rows | 2 |  | `fresh`, `newer` |\n")
}

func TestWithEveryFilePlacedTheUnplacedRowIsZero(t *testing.T) {
	question := &cut.Decl{Name: "elementRead", File: "elementread.go"}
	pkg := &cut.Package{Files: []cut.File{{Name: "elementread.go"}}, Decls: []*cut.Decl{question}}
	study := cut.NewStudy(pkg, &cut.Plan{
		Files:    map[string]cut.Home{"elementread.go": engine},
		Language: language,
	})

	text := contractText(study, []string{"elementRead"})

	assert.Contains(t, text, "| Files homes.go does not place, left out of both rows | 0 |  |  |\n")
}
