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

	vet(t, dir)
}

// vet builds and vets the module in dir.
func vet(t *testing.T, dir string) {
	t.Helper()
	cmd := exec.Command("go", "vet", "./...")
	cmd.Dir = dir
	out, err := cmd.CombinedOutput()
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

// folders are both kinds of a folder that moves: one that changes name,
// and one that keeps it.
func folders() (move.Rule, move.Rule) {
	computed := move.Rule{
		Name: "computed",
		From: "github.com/lantervale/ember/ui/internal/style",
		To:   "github.com/lantervale/ember/ui/internal/computed",
	}
	kit := move.Rule{
		Name: "kit",
		From: "github.com/lantervale/ember/ui/kit",
		To:   "github.com/lantervale/ember/kit",
	}

	return computed, kit
}

func TestAFolderMovesWithAllThatImportsIt(t *testing.T) {
	root := fixtures(t)
	dir := filepath.Join(root, "paths")
	computed, _ := folders()

	report, err := move.Run(dir, []move.Rule{computed}, true)

	require.NoError(t, err)
	want := read(t, filepath.Join(root, "want", "paths"))
	got := read(t, dir)
	require.Len(t, got, len(want))
	for name := range want {
		assert.Equal(t, want[name], got[name], name)
	}
	assert.FileExists(t, filepath.Join(dir, "ui/internal/computed/look.txt"))
	assert.NoDirExists(t, filepath.Join(dir, "ui/internal/style"))
	var left []string
	for _, l := range report.Left {
		left = append(left, l.String())
	}
	assert.Equal(t, []string{
		"docs/page.md:3:15: ui/internal/style: the folder named by hand",
		"ui/folder.go:3:14: ui/internal/style: the folder named by hand",
		"ui/folder.go:4:17: ui/internal/style: the folder named by hand",
		"ui/long.go:5:121: the line: 122 characters now, over 120: to wrap",
	}, left)
	vet(t, dir)

	again, err := move.Run(dir, []move.Rule{computed}, true)

	require.NoError(t, err)
	assert.Empty(t, again.Changed)
	assert.Equal(t, got, read(t, dir))
}

func TestAFolderThatKeepsItsNameOnlyChangesImports(t *testing.T) {
	root := fixtures(t)
	ember, player := filepath.Join(root, "paths"), filepath.Join(root, "player")
	_, kit := folders()

	_, early := move.Run(player, []move.Rule{kit}, true)
	home, err := move.Run(ember, []move.Rule{kit}, true)
	require.NoError(t, err)
	away, err := move.Run(player, []move.Rule{kit}, true)
	require.NoError(t, err)

	require.ErrorContains(t, early, "ember/kit", "the game waits for an ember that has it")
	assert.Equal(t, []move.Change{{File: "docs/page.md", References: 1}}, home.Changed)
	assert.FileExists(t, filepath.Join(ember, "kit/kit.go"))
	assert.Equal(t, []move.Change{{File: "main.go", References: 1}}, away.Changed)
	assert.Contains(t, read(t, player)["main.go"], "\t\"github.com/lantervale/ember/kit\"\n")
	vet(t, ember)
	vet(t, player)
}

func TestAFolderDoesNotMoveOntoAnother(t *testing.T) {
	dir := filepath.Join(fixtures(t), "paths")
	require.NoError(t, os.MkdirAll(filepath.Join(dir, "kit"), 0o750))
	before := read(t, dir)
	_, kit := folders()

	_, err := move.Run(dir, []move.Rule{kit}, true)

	require.ErrorContains(t, err, "both ui/kit and kit are there")
	assert.Equal(t, before, read(t, dir))
}

func TestAFolderWhosePackageLeftKeepsWhatIsNoGo(t *testing.T) {
	dir := filepath.Join(fixtures(t), "paths")
	computed, _ := folders()
	_, err := move.Run(dir, []move.Rule{computed}, true)
	require.NoError(t, err)
	pin := filepath.Join(dir, "ui/internal/style/VERSION")
	require.NoError(t, os.MkdirAll(filepath.Dir(pin), 0o750))
	require.NoError(t, os.WriteFile(pin, []byte("1\n"), 0o600))
	late := "package ui\n\nimport \"github.com/lantervale/ember/ui/internal/style\"\n\nvar late = style.Look\n"
	require.NoError(t, os.WriteFile(filepath.Join(dir, "ui/late.go"), []byte(late), 0o600))

	again, err := move.Run(dir, []move.Rule{computed}, true)

	require.NoError(t, err, "a folder keeping what is no Go is not there to move")
	assert.Equal(t, []move.Change{{File: "ui/late.go", References: 2}}, again.Changed)
	assert.Contains(t, read(t, dir)["ui/late.go"], "\"github.com/lantervale/ember/ui/internal/computed\"")
	assert.Contains(t, read(t, dir)["ui/late.go"], "computed.Look", "the late file's qualifier follows the package's name")
	assert.FileExists(t, pin, "what the package left behind stays")
	assert.FileExists(t, filepath.Join(dir, "ui/internal/computed/style.go"))
	vet(t, dir)
}

func TestALateTestImportingALeftPackageChecksAgainstItsOwnBuild(t *testing.T) {
	dir := filepath.Join(fixtures(t), "paths")
	_, kit := folders()
	_, err := move.Run(dir, []move.Rule{kit}, true)
	require.NoError(t, err)
	door := "package ui\n\ntype Door struct{}\n"
	require.NoError(t, os.WriteFile(filepath.Join(dir, "ui/door.go"), []byte(door), 0o600))
	opens := "package kit\n\nimport \"github.com/lantervale/ember/ui\"\n\nfunc Open(ui.Door) int { return 2 }\n"
	require.NoError(t, os.WriteFile(filepath.Join(dir, "kit/door.go"), []byte(opens), 0o600))
	late := "package ui_test\n\nimport (\n\t\"testing\"\n\n\t\"github.com/lantervale/ember/ui\"\n" +
		"\t\"github.com/lantervale/ember/ui/kit\"\n)\n\nfunc TestLate(t *testing.T) { _ = kit.Open(ui.Door{}) }\n"
	require.NoError(t, os.WriteFile(filepath.Join(dir, "ui/late_test.go"), []byte(late), 0o600))

	again, err := move.Run(dir, []move.Rule{kit}, true)

	require.NoError(t, err, "the late test's ui is the one its build of kit imports")
	assert.Equal(t, []move.Change{{File: "ui/late_test.go", References: 1}}, again.Changed)
	assert.Contains(t, read(t, dir)["ui/late_test.go"], "\t\"github.com/lantervale/ember/kit\"\n")
	vet(t, dir)
}

func TestAMethodBecomesAFunctionOfItsReceiver(t *testing.T) {
	root := fixtures(t)
	dir := filepath.Join(root, "methods")
	text := move.Rule{
		Name: "text",
		From: "github.com/lantervale/ember/ui",
		To:   "github.com/lantervale/ember/css",
		Names: map[string]string{
			"Node.SetStyle":     "SetStyle",
			"Document.AddSheet": "AddSheet",
			"Sheet.Text":        "Text",
		},
		Common: []string{"Text"},
	}
	want := read(t, dir)
	for name, source := range read(t, filepath.Join(root, "want", "methods")) {
		want[name] = source
	}

	report, err := move.Run(dir, []move.Rule{text}, true)

	require.NoError(t, err)
	got := read(t, dir)
	for name := range want {
		assert.Equal(t, want[name], got[name], name)
	}
	var left []string
	for _, l := range report.Left {
		left = append(left, l.String())
		assert.Equal(t, l.File == "ui/ui.go", l.Expected, l.String())
	}
	assert.Equal(t, []string{
		"docs/page.md:1:84: AddSheet: a method, not called on a name",
		"docs/page.md:5:13: SetStyle: a method, not called on a name",
		"ui/ui.go:22:26: SetStyle: ember/css imports this package, so it cannot import ember/css",
		"uses/value.go:5:48: SetStyle: a method used as a value",
	}, left)
	vet(t, dir)

	again, err := move.Run(dir, []move.Rule{text}, true)

	require.NoError(t, err)
	assert.Empty(t, again.Changed)
}

func TestAMethodIsCalledOnWhatItTook(t *testing.T) {
	root := fixtures(t)
	dir := filepath.Join(root, "argument")
	remove := move.Rule{
		Name:       "remove",
		From:       "github.com/lantervale/ember/ui",
		OnArgument: []string{"Node.Remove"},
	}
	want := read(t, dir)
	for name, source := range read(t, filepath.Join(root, "want", "argument")) {
		want[name] = source
	}

	report, err := move.Run(dir, []move.Rule{remove}, true)

	require.NoError(t, err)
	got := read(t, dir)
	for name := range want {
		assert.Equal(t, want[name], got[name], name)
	}
	require.Len(t, report.Left, 1)
	assert.Equal(t, "uses/uses.go:33:59: Remove: a method used as a value", report.Left[0].String())
	assert.Equal(t, []move.Change{{File: "uses/uses.go", References: 7}}, report.Changed)
}

func TestAMethodIsWrittenAnotherWayAndOneByHandIsListed(t *testing.T) {
	root := fixtures(t)
	dir := filepath.Join(root, "respelled")
	node := move.Rule{
		Name: "node",
		From: "github.com/lantervale/ember/ui",
		Respelled: map[string]move.Spelling{
			"Node.Tag":   {Method: "TagName", Without: "String"},
			"Node.SetID": {Method: "SetAttr", First: `"id"`},
		},
		ByHand: map[string]string{"Node.Walk": "range over Descendants"},
	}
	want := read(t, dir)
	for name, source := range read(t, filepath.Join(root, "want", "respelled")) {
		want[name] = source
	}

	report, err := move.Run(dir, []move.Rule{node}, true)

	require.NoError(t, err)
	got := read(t, dir)
	for name := range want {
		assert.Equal(t, want[name], got[name], name)
	}
	var left []string
	for _, l := range report.Left {
		left = append(left, l.String())
	}
	assert.Equal(t, []string{
		"uses/uses.go:30:4: Walk: by hand: range over Descendants",
		"uses/uses.go:35:51: SetID: a method used as a value",
	}, left)
	assert.Equal(t, []move.Change{{File: "uses/uses.go", References: 7}}, report.Changed)
}

func TestAMethodIsCalledOnWhatIsBesideIt(t *testing.T) {
	root := fixtures(t)
	dir := filepath.Join(root, "beside")
	box := move.Rule{
		Name:     "box",
		From:     "github.com/lantervale/ember/ui",
		OnBeside: map[string]string{"Node.Box": "Document.BorderBox"},
	}
	want := read(t, dir)
	for name, source := range read(t, filepath.Join(root, "want", "beside")) {
		want[name] = source
	}

	report, err := move.Run(dir, []move.Rule{box}, true)

	require.NoError(t, err)
	got := read(t, dir)
	for name := range want {
		assert.Equal(t, want[name], got[name], name)
	}
	var left []string
	for _, l := range report.Left {
		left = append(left, l.String())
	}
	assert.Equal(t, []string{
		"uses/uses.go:33:13: Box: no Document is at hand",
		"uses/uses.go:39:72: Box: more than one Document is at hand: one, other",
		"uses/uses.go:41:44: Box: no Document is at hand",
		"uses/uses.go:43:74: Box: a method used as a value",
	}, left)
	assert.Equal(t, []move.Change{{File: "uses/uses.go", References: 6}}, report.Changed)
}
