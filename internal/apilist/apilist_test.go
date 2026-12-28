package apilist_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/lantervale/ember/internal/apilist"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func module(t *testing.T, files map[string]string) string {
	t.Helper()

	root := t.TempDir()
	for name, text := range files {
		path := filepath.Join(root, filepath.FromSlash(name))
		require.NoError(t, os.MkdirAll(filepath.Dir(path), 0o755))
		require.NoError(t, os.WriteFile(path, []byte(text), 0o644))
	}

	return root
}

func TestTheListHoldsEveryExportedNameWithItsSignature(t *testing.T) {
	root := module(t, map[string]string{
		"ui/ui.go": `package ui

const Max = 3

const (
	Small Size = iota
	Large
)

var Default Mode = 1

var hidden = 2

type Size int

type Node struct {
	Name  string
	child *Node
	Box
}

type Handler interface {
	Handle(event Event) error
	secret()
}

type Names = []string

type Set[T comparable] struct{ items map[T]bool }

func New(name string, opts ...Option) *Node { return nil }

func quiet() {}

func (n *Node) Append(children ...*Node) *Node { return n }

func (n Node) text() string { return "" }

func (s Set[T]) Has(item T) bool { return false }

type unexported struct{}

func (u unexported) Visible() {}
`,
	})

	got, err := apilist.Lines(root)

	require.NoError(t, err)
	assert.Equal(t, []string{
		"ui: const Large",
		"ui: const Max",
		"ui: const Small Size",
		"ui: func (*Node) Append(children ...*Node) *Node",
		"ui: func (Set[T]) Has(item T) bool",
		"ui: func New(name string, opts ...Option) *Node",
		"ui: type Handler interface",
		"ui: type Handler method Handle(event Event) error",
		"ui: type Names = []string",
		"ui: type Node embeds Box",
		"ui: type Node field Name string",
		"ui: type Node struct",
		"ui: type Set[T comparable] struct",
		"ui: type Size int",
		"ui: var Default Mode",
	}, got)
}

func TestTheListLeavesOutWhatAProgramDoesNotImport(t *testing.T) {
	source := "package a\n\nfunc Name() {}\n"
	root := module(t, map[string]string{
		"a/a.go":                source,
		"a/a_test.go":           source,
		"internal/b/b.go":       source,
		"a/internal/c/c.go":     source,
		"tools/d/d.go":          source,
		"examples/e/e.go":       source,
		"games/f/f.go":          source,
		"a/testdata/g/g.go":     source,
		".hidden/h/h.go":        source,
		"cmd/main.go":           "package main\n\nfunc Name() {}\n",
		"deep/er/package/i.go":  "package i\n\nfunc Deep() {}\n",
		"a/external_test_x.txt": "not go",
	})

	got, err := apilist.Lines(root)

	require.NoError(t, err)
	assert.Equal(t, []string{
		"a: func Name()",
		"deep/er/package: func Deep()",
	}, got)
}

func TestTheFilesOfEverySystemAreRead(t *testing.T) {
	root := module(t, map[string]string{
		"p/p_darwin.go":  "package p\n\nfunc Open(path string) error { return nil }\n",
		"p/p_windows.go": "package p\n\nfunc Open(path string) error { return nil }\n",
		"p/p_other.go":   "//go:build !darwin\n\npackage p\n\nfunc Close() {}\n",
	})

	got, err := apilist.Lines(root)

	require.NoError(t, err)
	assert.Equal(t, []string{"p: func Close()", "p: func Open(path string) error"}, got)
}

func TestTheRootPackageIsNamedByItsOwnName(t *testing.T) {
	root := module(t, map[string]string{
		"ember.go": "package ember\n\nfunc New() {}\n",
	})

	got, err := apilist.Lines(root)

	require.NoError(t, err)
	assert.Equal(t, []string{"ember: func New()"}, got)
}

func TestWhatChangedNamesTheLinesAddedAndRemoved(t *testing.T) {
	written := []string{"a: func One()", "a: func Two()", "a: func Three()"}
	found := []string{"a: func One()", "a: func Three(n int)", "a: func Four()"}

	added, removed := apilist.Changed(written, found)

	assert.Equal(t, []string{"a: func Four()", "a: func Three(n int)"}, added)
	assert.Equal(t, []string{"a: func Three()", "a: func Two()"}, removed)
}

func TestAListIsReadBackAsItWasWritten(t *testing.T) {
	lines := []string{"a: func One()", "b: const Max"}

	text := apilist.Text(lines)
	back := apilist.Parse(text)

	assert.Equal(t, "a: func One()\nb: const Max\n", text)
	assert.Equal(t, lines, back)
}

func TestAnAliasOfAnInternalTypeHoldsItsMembersUnderThePublicName(t *testing.T) {
	root := module(t, map[string]string{
		"go.mod": "module example.com/m\n",
		"ui/ui.go": `package ui

import "example.com/m/internal/dom"

type Node = dom.Node

type Rule = dom.Declaration

type Plain = dom.Plain
`,
		"internal/dom/node.go": `package dom

type Node struct {
	Name string
	next *Node
	Box
}

func (n *Node) Append(children ...*Node) *Node { return n }

func (n *Node) hidden() {}

func (n Node) Text() string { return "" }
`,
		"internal/dom/declaration.go": `package dom

type Declaration interface {
	Value() string
	secret()
}

type Plain int

func (p Plain) Double() Plain { return p * 2 }

type Other struct{ Skipped int }
`,
	})

	got, err := apilist.Lines(root)

	require.NoError(t, err)
	assert.Equal(t, []string{
		"ui: func (*Node) Append(children ...*Node) *Node",
		"ui: func (Node) Text() string",
		"ui: func (Plain) Double() Plain",
		"ui: type Node = dom.Node",
		"ui: type Node embeds Box",
		"ui: type Node field Name string",
		"ui: type Plain = dom.Plain",
		"ui: type Rule = dom.Declaration",
		"ui: type Rule method Value() string",
	}, got)
}
