package ember_test

import (
	"fmt"
	"os"
	"strings"
	"testing"

	"github.com/lantervale/ember/internal/apilist"
	"github.com/stretchr/testify/require"
)

const shownChanges = 40

// api.txt holds every public name of the packages a program imports, one with its
// signature a line, so that a pull request shows the change of the API. A name added,
// renamed or removed fails this test until `go run ./tools/api` writes the list again.
func TestThePublicAPIIsWritten(t *testing.T) {
	t.Parallel()
	found, err := apilist.Lines(".")
	require.NoError(t, err)
	text, err := os.ReadFile("api.txt")
	require.NoError(t, err, "api.txt is missing: run `go run ./tools/api` to write it")

	added, removed := apilist.Changed(apilist.Parse(string(text)), found)

	if len(added) > 0 || len(removed) > 0 {
		t.Fatal(whatChangedInTheAPI(added, removed))
	}
}

func whatChangedInTheAPI(added, removed []string) string {
	var report strings.Builder
	report.WriteString("run `go run ./tools/api` and commit api.txt: ")
	report.WriteString("the public names changed, and api.txt, which lists them, did not\n")
	report.WriteString(changedLines("added", added))
	report.WriteString(changedLines("removed", removed))

	return report.String()
}

func changedLines(what string, lines []string) string {
	if len(lines) == 0 {
		return ""
	}

	var report strings.Builder
	fmt.Fprintf(&report, "%s (%d):\n", what, len(lines))
	for i, line := range lines {
		if i == shownChanges {
			fmt.Fprintf(&report, "  … and %d more\n", len(lines)-shownChanges)

			break
		}
		report.WriteString("  " + line + "\n")
	}

	return report.String()
}

func TestWhatChangedInTheAPINamesTheCommandAndTheLines(t *testing.T) {
	t.Parallel()

	report := whatChangedInTheAPI([]string{"ui: func New()"}, []string{"ui: func Old()"})

	require.True(t, strings.HasPrefix(report, "run `go run ./tools/api`"))
	require.Contains(t, report, "added (1):\n  ui: func New()")
	require.Contains(t, report, "removed (1):\n  ui: func Old()")
}

func TestAReportOfManyChangesIsCutShort(t *testing.T) {
	t.Parallel()
	var many []string
	for i := range shownChanges + 5 {
		many = append(many, fmt.Sprintf("a: func F%d()", i))
	}

	report := changedLines("added", many)

	require.Contains(t, report, "… and 5 more")
}
