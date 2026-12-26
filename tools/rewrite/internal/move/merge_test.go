package move_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/lantervale/ember/tools/rewrite/internal/move"
)

// language merges the folder ui/css in the package css.
func language() move.Rule {
	return move.Rule{
		Name: "css",
		From: "github.com/lantervale/ember/ui/css",
		To:   "github.com/lantervale/ember/css",
		Merge: &move.Merge{
			Files: map[string]string{"inspect.go": "documentinspect.go"},
			Names: map[string]string{"blockOf": "copiedBlockOf"},
		},
	}
}

// merging is the fixture module of a merge, in a folder of the test's own.
func merging(t *testing.T) string {
	t.Helper()

	return filepath.Join(fixtures(t), "merge")
}

func put(t *testing.T, dir, name, text string) {
	t.Helper()
	require.NoError(t, os.WriteFile(filepath.Join(dir, name), []byte(text), 0o600))
}

func leftIn(report move.Report) []string {
	left := make([]string, 0, len(report.Left))
	for _, l := range report.Left {
		left = append(left, l.String())
	}

	return left
}

func TestAFolderMergesIntoAPackageThatExists(t *testing.T) {
	root := fixtures(t)
	dir := filepath.Join(root, "merge")

	report, err := move.Run(dir, []move.Rule{language()}, true)

	require.NoError(t, err)
	want := read(t, filepath.Join(root, "want", "merge"))
	got := read(t, dir)
	require.Len(t, got, len(want))
	for name := range want {
		assert.Equal(t, want[name], got[name], name)
	}
	assert.FileExists(t, filepath.Join(dir, "css/testdata/sheet.txt"))
	assert.NoDirExists(t, filepath.Join(dir, "ui/css"))
	assert.Equal(t, []string{
		"docs/page.md:3:21: ui/css: the folder named by hand",
		"ui/css/guide_test.go:17:27: ../ui.go: a path out of the folder that moves",
		"ui/css/outside_test.go:9:2: ember/ui/internal/chrome: only what is under ember/ui may import it",
		"ui/language_test.go:6:2: ember/ui/css: " +
			"ember/css imports this package, so it cannot import ember/css",
	}, leftIn(report))
}

func TestWhatWasMergedBuildsOnceWhatIsLeftIsDone(t *testing.T) {
	dir := merging(t)
	_, err := move.Run(dir, []move.Rule{language()}, true)
	require.NoError(t, err)

	require.NoError(t, os.Remove(filepath.Join(dir, "ui/language_test.go")))
	require.NoError(t, os.Remove(filepath.Join(dir, "css/outside_test.go")))

	vet(t, dir)
}

func TestASecondMergeChangesNothing(t *testing.T) {
	dir := merging(t)
	_, err := move.Run(dir, []move.Rule{language()}, true)
	require.NoError(t, err)
	require.NoError(t, os.Remove(filepath.Join(dir, "ui/language_test.go")))
	before := read(t, dir)

	again, err := move.Run(dir, []move.Rule{language()}, true)

	require.NoError(t, err)
	assert.Empty(t, again.Changed)
	assert.Equal(t, before, read(t, dir))
}

func TestAMergeThatDoesNotWriteOnlyReports(t *testing.T) {
	dir := merging(t)
	before := read(t, dir)

	report, err := move.Run(dir, []move.Rule{language()}, false)

	require.NoError(t, err)
	assert.NotEmpty(t, report.Changed)
	assert.Equal(t, before, read(t, dir))
}

func TestAMergeListsWhatClashesAndRefusesToWrite(t *testing.T) {
	cases := map[string]struct {
		put, text string
		told      move.Merge
		clash     string
	}{
		"a file": {
			told:  move.Merge{Names: map[string]string{"blockOf": "copiedBlockOf"}},
			clash: "inspect.go: ember/css has a file of this name, to be given another",
		},
		"a file renamed to one that comes": {
			told: move.Merge{
				Files: map[string]string{"inspect.go": "sheet.go"},
				Names: map[string]string{"blockOf": "copiedBlockOf"},
			},
			clash: "sheet.go: ember/css has a file of this name, to be given another",
		},
		"a name": {
			told:  move.Merge{Files: map[string]string{"inspect.go": "documentinspect.go"}},
			clash: "ui/css/sheet.go:36:6: blockOf: both packages declare it",
		},
		"a name of another build": {
			put:   "css/there_windows.go",
			text:  "package css\n\nfunc Inspect() {}\n",
			told:  *language().Merge,
			clash: "Inspect: both packages declare it",
		},
		"an import": {
			put:   "ui/css/word.go",
			text:  "package css\n\nvar strings = 1\n",
			told:  *language().Merge,
			clash: "strings: the other package's import has this name",
		},
		"a name of the external tests": {
			put:   "css/again_test.go",
			text:  "package css_test\n\nfunc TestAStyleIsGiven() {}\n",
			told:  *language().Merge,
			clash: "TestAStyleIsGiven: both packages declare it",
		},
	}
	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			dir := merging(t)
			if c.put != "" {
				put(t, dir, c.put, c.text)
			}
			before := read(t, dir)
			rule := language()
			rule.Merge = &c.told

			report, listed := move.Run(dir, []move.Rule{rule}, false)
			_, refused := move.Run(dir, []move.Rule{rule}, true)

			require.NoError(t, listed)
			assert.Contains(t, joined(leftIn(report)), c.clash)
			require.ErrorContains(t, refused, c.clash)
			assert.Equal(t, before, read(t, dir), "nothing is half done")
		})
	}
}

func joined(lines []string) string {
	all := ""
	for _, line := range lines {
		all += line + "\n"
	}

	return all
}

func TestAMergeRefusesWhatItIsWronglyTold(t *testing.T) {
	dir := merging(t)
	rule := language()
	rule.Merge = &move.Merge{
		Files: map[string]string{"absent.go": "there.go"},
		Names: map[string]string{"absent": "there", "SetStyle": "PutStyle"},
	}

	_, err := move.Run(dir, []move.Rule{rule}, true)

	require.ErrorContains(t, err, "css has no file absent.go")
	require.ErrorContains(t, err, "css has no absent")
	require.ErrorContains(t, err, "SetStyle is exported")
}

func TestAMergeRefusesANameSomethingNearerHides(t *testing.T) {
	dir := merging(t)
	put(t, dir, "css/hiding.go", `package css

import "github.com/lantervale/ember/ui/css"

func textOf(Sheet string) string { return css.Parse(Sheet).Text + (&css.Sheet{}).Text }
`)

	_, err := move.Run(dir, []move.Rule{language()}, true)

	require.ErrorContains(t, err, "hiding.go: 5:")
	require.ErrorContains(t, err, "Sheet would be the Sheet nearer to it")
}

func TestAPageThatImportsBothIsLeft(t *testing.T) {
	dir := merging(t)
	page := "# Both\n\n```go\nimport (\n" +
		"\tembercss \"github.com/lantervale/ember/css\"\n" +
		"\t\"github.com/lantervale/ember/ui/css\"\n)\n\n" +
		"embercss.SetStyle(n, css.Parse(text))\n```\n"
	put(t, dir, "docs/both.md", page)

	report, err := move.Run(dir, []move.Rule{language()}, true)

	require.NoError(t, err)
	assert.Contains(t, leftIn(report), "docs/both.md:6:2: ember/ui/css: the code imports ember/css too")
	assert.Equal(t, page, read(t, dir)["docs/both.md"])
}

func TestAMergeRunsAlone(t *testing.T) {
	_, kit := folders()

	_, err := move.Run(merging(t), []move.Rule{language(), kit}, false)

	require.ErrorContains(t, err, "runs alone")
}
