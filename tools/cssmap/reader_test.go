package main

import (
	"go/ast"
	"go/parser"
	"go/token"
	"io/fs"
	"maps"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// The border between ui and the language is the reader of stylesheets: what ui asks
// of it is what decision 0301 lists, and all of it.
func TestTheReadersQuestionsAreTheRecords(t *testing.T) {
	t.Parallel()
	listed := readersQuestionsOfTheRecord(t)

	assert.ElementsMatch(t, listed, readersMethods(t), "the interface")
	assert.ElementsMatch(t, listed, askedOfTheReader(t, "../../ui"), "what ui asks")
}

func readersQuestionsOfTheRecord(t *testing.T) []string {
	t.Helper()
	records, err := filepath.Glob(filepath.FromSlash("../../docs/99-decisions/0301-*.md"))
	require.NoError(t, err)
	require.Len(t, records, 1, "decision 0301, the contract's record")
	text, err := os.ReadFile(records[0])
	require.NoError(t, err)

	_, questions, found := strings.Cut(string(text), "Its questions are ")
	require.True(t, found, "the record's list of the reader's questions")
	questions, _, _ = strings.Cut(questions, ". ")

	var names []string
	for _, name := range regexp.MustCompile("`([A-Za-z]+)`").FindAllStringSubmatch(questions, -1) {
		names = append(names, name[1])
	}

	return names
}

// readersMethods are the methods of rules.Reader.
func readersMethods(t *testing.T) []string {
	t.Helper()
	path := filepath.FromSlash("../../internal/rules/reader.go")
	f, err := parser.ParseFile(token.NewFileSet(), path, nil, 0)
	require.NoError(t, err)

	var names []string
	ast.Inspect(f, func(n ast.Node) bool {
		declared, isType := n.(*ast.TypeSpec)
		if !isType || declared.Name.Name != "Reader" {
			return true
		}
		reader, isInterface := declared.Type.(*ast.InterfaceType)
		require.True(t, isInterface, "Reader is an interface")
		for _, method := range reader.Methods.List {
			names = append(names, method.Names[0].Name)
		}

		return false
	})

	return names
}

// askedOfTheReader are the methods the code under folder calls on the reader plugged
// in: on rules.CurrentReader(), or on a variable named reader.
func askedOfTheReader(t *testing.T, folder string) []string {
	t.Helper()
	asked := map[string]bool{}
	err := filepath.WalkDir(filepath.FromSlash(folder), func(path string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() || !strings.HasSuffix(path, ".go") || strings.HasSuffix(path, "_test.go") {
			return err
		}
		f, err := parser.ParseFile(token.NewFileSet(), path, nil, 0)
		if err != nil {
			return err
		}
		if !namesTheReader(f) {
			return nil
		}
		ast.Inspect(f, func(n ast.Node) bool {
			if called, isSelector := n.(*ast.SelectorExpr); isSelector && isTheReader(called.X) {
				asked[called.Sel.Name] = true
			}

			return true
		})

		return nil
	})
	require.NoError(t, err)

	return slices.Collect(maps.Keys(asked))
}

// namesTheReader is whether f asks for the reader plugged in.
func namesTheReader(f *ast.File) bool {
	found := false
	ast.Inspect(f, func(n ast.Node) bool {
		if e, isExpression := n.(ast.Expr); isExpression && isCurrentReader(e) {
			found = true
		}

		return !found
	})

	return found
}

func isTheReader(e ast.Expr) bool {
	if name, isName := e.(*ast.Ident); isName {
		return name.Name == "reader"
	}

	return isCurrentReader(e)
}

func isCurrentReader(e ast.Expr) bool {
	call, isCall := e.(*ast.CallExpr)
	if !isCall {
		return false
	}
	called, isSelector := call.Fun.(*ast.SelectorExpr)

	return isSelector && called.Sel.Name == "CurrentReader"
}
