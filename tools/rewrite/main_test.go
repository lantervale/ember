package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// module is a small game that uses ember, in a folder of its own beside a
// small ember.
func module(t *testing.T) string {
	t.Helper()
	t.Setenv("GOWORK", "off")
	t.Setenv("GOFLAGS", "")
	root := t.TempDir()
	require.NoError(t, os.CopyFS(root, os.DirFS("internal/move/testdata")))

	return filepath.Join(root, "game")
}

func TestWithoutARuleItListsThem(t *testing.T) {
	var out, complaints strings.Builder

	code := run(nil, &out, &complaints)

	assert.Equal(t, 0, code)
	assert.Contains(t, out.String(), "text ")
	assert.Contains(t, out.String(), "elements ")
}

func TestItReportsAndWritesNothingUnlessAsked(t *testing.T) {
	dir := module(t)
	var out, complaints strings.Builder

	code := run([]string{"-rule", "text,elements", dir}, &out, &complaints)

	assert.Equal(t, 0, code, complaints.String())
	total := dir + ": 2 references to rewrite in 1 files, 0 left, 0 stay in their own package\n"
	assert.Equal(t, "main.go: 2\n"+total, out.String())
	text, err := os.ReadFile(filepath.Join(dir, "main.go"))
	require.NoError(t, err)
	assert.Contains(t, string(text), "ui.Div")
}

func TestAPackageUsingItsOwnNamesIsNoFailure(t *testing.T) {
	dir := filepath.Join(filepath.Dir(module(t)), "ember")
	require.NoError(t, os.RemoveAll(filepath.Join(dir, "docs", "unsure.md")))
	var out, complaints strings.Builder

	code := run([]string{"-rule", "elements", dir}, &out, &complaints)

	assert.Equal(t, 0, code, complaints.String())
	assert.Contains(t, out.String(), "stays: ui/inside_test.go:6:5: Div: ")
}

func TestItRefusesToWriteForAHomeWithoutTheNames(t *testing.T) {
	var out, complaints strings.Builder

	code := run([]string{"-w", "-rule", "elements", module(t)}, &out, &complaints)

	assert.Equal(t, 2, code)
	assert.Contains(t, complaints.String(), "ember/html has no A yet")
}

func TestAnUnknownRuleIsSaidSo(t *testing.T) {
	var out, complaints strings.Builder

	code := run([]string{"-rule", "txet"}, &out, &complaints)

	assert.Equal(t, 2, code)
	assert.Contains(t, complaints.String(), `"txet"`)
}

// engineModule is a small ember whose ui draws with a package of the engine
// still in ui/internal.
func engineModule(t *testing.T) string {
	t.Helper()
	t.Setenv("GOWORK", "off")
	t.Setenv("GOFLAGS", "")
	root := t.TempDir()

	for name, text := range map[string]string{
		"go.mod":                         "module github.com/lantervale/ember\n\ngo 1.27\n",
		"ui/internal/outline/outline.go": "package outline\n\nfunc Of() int { return 1 }\n",
		"ui/paint/paint.go": "package paint\n\n" +
			"import \"github.com/lantervale/ember/ui/internal/outline\"\n\n" +
			"func Paint() int { return outline.Of() }\n",
	} {
		file := filepath.Join(root, filepath.FromSlash(name))
		require.NoError(t, os.MkdirAll(filepath.Dir(file), 0o755))
		require.NoError(t, os.WriteFile(file, []byte(text), 0o600))
	}

	return root
}

func TestAnEnginePackageLeavesUI(t *testing.T) {
	dir := engineModule(t)
	var out, complaints strings.Builder

	code := run([]string{"-w", "-rule", "outline", dir}, &out, &complaints)

	require.Equal(t, 0, code, complaints.String())
	assert.NoDirExists(t, filepath.Join(dir, "ui", "internal", "outline"))
	assert.FileExists(t, filepath.Join(dir, "internal", "outline", "outline.go"))
	text, err := os.ReadFile(filepath.Join(dir, "ui", "paint", "paint.go"))
	require.NoError(t, err)
	assert.Contains(t, string(text), `"github.com/lantervale/ember/internal/outline"`)
	assert.Contains(t, string(text), "outline.Of()")
}

// A package that moves with the one it imports finds it at its new home.
func TestTheTreeLeavesUIWithTheComputedStyle(t *testing.T) {
	dir := engineModule(t)
	for name, text := range map[string]string{
		"ui/internal/computed/computed.go": "package computed\n\ntype Computed struct{}\n",
		"ui/internal/dom/dom.go": "package dom\n\n" +
			"import \"github.com/lantervale/ember/ui/internal/computed\"\n\n" +
			"type Node struct{ Style *computed.Computed }\n",
		"ui/node.go": "package ui\n\n" +
			"import \"github.com/lantervale/ember/ui/internal/dom\"\n\n" +
			"type Node = dom.Node\n",
	} {
		file := filepath.Join(dir, filepath.FromSlash(name))
		require.NoError(t, os.MkdirAll(filepath.Dir(file), 0o755))
		require.NoError(t, os.WriteFile(file, []byte(text), 0o600))
	}
	var out, complaints strings.Builder

	code := run([]string{"-w", "-rule", "computed-internal,dom", dir}, &out, &complaints)

	require.Equal(t, 0, code, complaints.String())
	assert.NoDirExists(t, filepath.Join(dir, "ui", "internal", "computed"))
	assert.NoDirExists(t, filepath.Join(dir, "ui", "internal", "dom"))
	assert.FileExists(t, filepath.Join(dir, "internal", "computed", "computed.go"))
	tree, err := os.ReadFile(filepath.Join(dir, "internal", "dom", "dom.go"))
	require.NoError(t, err)
	assert.Contains(t, string(tree), `"github.com/lantervale/ember/internal/computed"`)
	node, err := os.ReadFile(filepath.Join(dir, "ui", "node.go"))
	require.NoError(t, err)
	assert.Contains(t, string(node), `"github.com/lantervale/ember/internal/dom"`)
}
