package move_test

import (
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/lantervale/ember/tools/rewrite/internal/move"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// rules are both kinds the fixtures move: elements to html, text to css.
func rules() []move.Rule {
	elements := move.Rule{
		Name:  "elements",
		From:  "github.com/lantervale/ember/ui",
		To:    "github.com/lantervale/ember/html",
		Names: move.Same("Div", "Span"),
	}
	text := move.Rule{
		Name:  "text",
		From:  "github.com/lantervale/ember/ui",
		To:    "github.com/lantervale/ember/css",
		Names: move.Same("Style"),
	}

	return []move.Rule{elements, text}
}

// fixtures copies the fixture modules to a folder of the test's own, away
// from the workspace, and gives that folder.
func fixtures(t *testing.T) string {
	t.Helper()
	t.Setenv("GOWORK", "off")
	t.Setenv("GOFLAGS", "")
	root := t.TempDir()
	require.NoError(t, os.CopyFS(root, os.DirFS("testdata")))

	return root
}

// read is every Go file and page under dir, by its path from there.
func read(t *testing.T, dir string) map[string]string {
	t.Helper()
	files := map[string]string{}
	err := filepath.WalkDir(dir, func(path string, d fs.DirEntry, err error) error {
		kind := filepath.Ext(path)
		if err != nil || d.IsDir() || kind != ".go" && kind != ".md" {
			return err
		}
		text, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		name, err := filepath.Rel(dir, path)
		files[filepath.ToSlash(name)] = string(text)

		return err
	})
	require.NoError(t, err)

	return files
}

func TestEveryFileBecomesWhatItsFixtureSays(t *testing.T) {
	for _, module := range []string{"ember", "game"} {
		t.Run(module, func(t *testing.T) {
			root := fixtures(t)
			dir := filepath.Join(root, module)
			want := read(t, dir)
			for name, text := range read(t, filepath.Join(root, "want", module)) {
				want[name] = text
			}

			_, err := move.Run(dir, rules(), true)

			require.NoError(t, err)
			got := read(t, dir)
			require.Len(t, got, len(want))
			for name := range want {
				assert.Equal(t, want[name], got[name], name)
			}
		})
	}
}

func TestWhatWasRewrittenBuilds(t *testing.T) {
	root := fixtures(t)
	dir := filepath.Join(root, "ember")
	_, err := move.Run(dir, rules(), true)
	require.NoError(t, err)

	vet := exec.Command("go", "vet", "./...")
	vet.Dir = dir
	out, err := vet.CombinedOutput()

	require.NoError(t, err, string(out))
}

func TestASecondRunChangesNothing(t *testing.T) {
	dir := filepath.Join(fixtures(t), "ember")
	_, err := move.Run(dir, rules(), true)
	require.NoError(t, err)
	once := read(t, dir)

	report, err := move.Run(dir, rules(), true)

	require.NoError(t, err)
	assert.Empty(t, report.Changed)
	assert.Equal(t, once, read(t, dir))
}

func TestOneRuleRunsAlone(t *testing.T) {
	dir := filepath.Join(fixtures(t), "game")

	_, err := move.Run(dir, rules()[1:], true)

	require.NoError(t, err)
	main := read(t, dir)["main.go"]
	assert.Contains(t, main, `ui.Div(css.Style(""))`)
}

func TestARunThatDoesNotWriteOnlyReports(t *testing.T) {
	dir := filepath.Join(fixtures(t), "game")
	before := read(t, dir)

	report, err := move.Run(dir, rules(), false)

	require.NoError(t, err)
	assert.Equal(t, []move.Change{{File: "main.go", References: 2}}, report.Changed)
	assert.Equal(t, before, read(t, dir))
}

func TestWhatNoRuleCanRewriteIsListedWithItsReason(t *testing.T) {
	dir := filepath.Join(fixtures(t), "ember")

	report, err := move.Run(dir, rules(), true)

	require.NoError(t, err)
	var left []string
	for _, l := range report.Left {
		left = append(left, l.String())
	}
	assert.Equal(t, []string{
		"cases/dotted.go:5:28: Style: ui is imported with a dot",
		"css/words/words.go:6:33: Style: ember/css imports this package, so it cannot import ember/css",
		"docs/unsure.md:5:4: Div: ui is something else in this code",
		"docs/unsure.md:10:16: Style: css is something else in this code",
		"docs/unsure.md:14:6: Div: in a block that is not Go",
		"docs/unsure.md:15:6: Span: in a block that is not Go",
		"ui/inside_test.go:6:5: Div: ember/html imports this package, so it cannot import ember/html",
	}, left)
}

func TestAPackageCannotNameItsOwnThroughAHomeThatIsNotThereYet(t *testing.T) {
	dir := filepath.Join(fixtures(t), "ember")
	missing := rules()[0]
	missing.To = "github.com/lantervale/ember/markup"

	report, err := move.Run(dir, []move.Rule{missing}, false)

	require.NoError(t, err)
	why := "used inside its own package, which would have to import ember/markup"
	want := move.Left{
		File:     "ui/inside_test.go",
		Line:     6,
		Column:   5,
		Name:     "Div",
		Why:      why,
		Expected: true,
	}
	assert.Contains(t, report.Left, want)
}

func TestNothingIsWrittenBeforeTheNewHomeHasTheNames(t *testing.T) {
	dir := filepath.Join(fixtures(t), "game")
	before := read(t, dir)
	missing := rules()[0]
	missing.To = "github.com/lantervale/ember/markup"
	unnamed := rules()[0]
	unnamed.To = "github.com/lantervale/ember/css"

	_, noPackage := move.Run(dir, []move.Rule{missing}, true)
	_, noName := move.Run(dir, []move.Rule{unnamed}, true)
	_, dry := move.Run(dir, []move.Rule{missing}, false)

	require.ErrorContains(t, noPackage, "github.com/lantervale/ember/markup")
	require.ErrorContains(t, noName, "Div")
	require.NoError(t, dry, "a report needs no new home")
	assert.Equal(t, before, read(t, dir))
}

func TestCodeThatDoesNotTypeCheckIsRefused(t *testing.T) {
	dir := filepath.Join(fixtures(t), "game")
	broken := "package main\n\nimport \"github.com/lantervale/ember/ui\"\n\nvar broken = ui.Div(unknown)\n"
	require.NoError(t, os.WriteFile(filepath.Join(dir, "broken.go"), []byte(broken), 0o600))

	_, err := move.Run(dir, rules(), true)

	require.ErrorContains(t, err, "unknown")
	assert.True(t, strings.Contains(read(t, dir)["main.go"], "ui.Div"), "nothing is half done")
}
