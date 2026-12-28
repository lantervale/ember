// Package apilist writes the public names of ember as a list of lines: one name with
// its signature a line, sorted. A pull request that adds, renames or removes a name
// changes the list with it, so the change of the API shows beside the code.
package apilist

import (
	"bytes"
	"go/ast"
	"go/parser"
	"go/printer"
	"go/token"
	"io/fs"
	"path"
	"path/filepath"
	"slices"
	"strings"
)

// Lines are the exported names of the packages a program imports under root: those
// outside internal, tools, examples, games and testdata folders, and no command.
// Every file counts, whatever its build constraint, so the list is the same on each
// system.
func Lines(root string) ([]string, error) {
	seen := map[string]bool{}

	err := filepath.WalkDir(root, func(name string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			return skipFolder(root, name)
		}
		if !strings.HasSuffix(name, ".go") || strings.HasSuffix(name, "_test.go") {
			return nil
		}

		lines, err := fileLines(root, name)
		for _, line := range lines {
			seen[line] = true
		}

		return err
	})
	if err != nil {
		return nil, err
	}

	lines := make([]string, 0, len(seen))
	for line := range seen {
		lines = append(lines, line)
	}
	slices.Sort(lines)

	return lines, nil
}

// Text is the lines as the file holds them, one to a line.
func Text(lines []string) string {
	var text strings.Builder
	for _, line := range lines {
		text.WriteString(line)
		text.WriteByte('\n')
	}

	return text.String()
}

// Parse is the lines of a file written by Text.
func Parse(text string) []string {
	var lines []string
	for line := range strings.SplitSeq(text, "\n") {
		if line != "" {
			lines = append(lines, line)
		}
	}

	return lines
}

// Changed are the lines found that the written list lacks, and the lines it has that
// were not found, each sorted.
func Changed(written, found []string) ([]string, []string) {
	var added, removed []string
	for _, line := range found {
		if !slices.Contains(written, line) {
			added = append(added, line)
		}
	}
	for _, line := range written {
		if !slices.Contains(found, line) {
			removed = append(removed, line)
		}
	}
	slices.Sort(added)
	slices.Sort(removed)

	return added, removed
}

func skipFolder(root, name string) error {
	if name == root {
		return nil
	}

	base := filepath.Base(name)
	hidden := strings.HasPrefix(base, ".") || strings.HasPrefix(base, "_")
	if hidden || slices.Contains([]string{"internal", "tools", "examples", "games", "testdata", "vendor"}, base) {
		return filepath.SkipDir
	}

	return nil
}

func fileLines(root, name string) ([]string, error) {
	files := token.NewFileSet()
	file, err := parser.ParseFile(files, name, nil, parser.SkipObjectResolution)
	if err != nil {
		return nil, err
	}
	if file.Name.Name == "main" {
		return nil, nil
	}

	folder, err := filepath.Rel(root, filepath.Dir(name))
	if err != nil {
		return nil, err
	}
	home := path.Clean(filepath.ToSlash(folder))
	if home == "." {
		home = file.Name.Name
	}

	var lines []string
	for _, decl := range file.Decls {
		switch decl := decl.(type) {
		case *ast.FuncDecl:
			lines = append(lines, funcLines(files, decl)...)
		case *ast.GenDecl:
			lines = append(lines, genLines(files, decl)...)
		}
	}

	prefixed := make([]string, 0, len(lines))
	for _, line := range lines {
		prefixed = append(prefixed, home+": "+line)
	}

	return prefixed, nil
}

func funcLines(files *token.FileSet, decl *ast.FuncDecl) []string {
	if !decl.Name.IsExported() {
		return nil
	}

	signature := decl.Type
	text := "func " + show(files, decl.Name) + strings.TrimPrefix(show(files, signature), "func")
	if signature.TypeParams != nil {
		text = "func " + show(files, decl.Name) + typeParams(files, signature.TypeParams) +
			strings.TrimPrefix(show(files, withoutTypeParams(signature)), "func")
	}
	if decl.Recv == nil {
		return []string{text}
	}

	receiver := decl.Recv.List[0].Type
	if !exportedType(receiver) {
		return nil
	}

	return []string{"func (" + show(files, receiver) + ") " + strings.TrimPrefix(text, "func ")}
}

func withoutTypeParams(signature *ast.FuncType) *ast.FuncType {
	plain := *signature
	plain.TypeParams = nil

	return &plain
}

func genLines(files *token.FileSet, decl *ast.GenDecl) []string {
	var lines []string
	for _, spec := range decl.Specs {
		switch spec := spec.(type) {
		case *ast.ValueSpec:
			lines = append(lines, valueLines(files, decl.Tok, spec)...)
		case *ast.TypeSpec:
			lines = append(lines, typeLines(files, spec)...)
		}
	}

	return lines
}

func valueLines(files *token.FileSet, kind token.Token, spec *ast.ValueSpec) []string {
	var lines []string
	for _, name := range spec.Names {
		if !name.IsExported() {
			continue
		}

		line := kind.String() + " " + name.Name
		if spec.Type != nil {
			line += " " + show(files, spec.Type)
		}
		lines = append(lines, line)
	}

	return lines
}

func typeLines(files *token.FileSet, spec *ast.TypeSpec) []string {
	if !spec.Name.IsExported() {
		return nil
	}

	name := spec.Name.Name
	if spec.TypeParams != nil {
		name += typeParams(files, spec.TypeParams)
	}

	switch kind := spec.Type.(type) {
	case *ast.StructType:
		return append([]string{"type " + name + " struct"}, fieldLines(files, spec.Name.Name, kind.Fields)...)
	case *ast.InterfaceType:
		return append([]string{"type " + name + " interface"}, methodLines(files, spec.Name.Name, kind.Methods)...)
	}

	joined := " "
	if spec.Assign.IsValid() {
		joined = " = "
	}

	return []string{"type " + name + joined + show(files, spec.Type)}
}

func fieldLines(files *token.FileSet, owner string, fields *ast.FieldList) []string {
	var lines []string
	for _, field := range fields.List {
		if len(field.Names) == 0 {
			if exportedType(field.Type) {
				lines = append(lines, "type "+owner+" embeds "+show(files, field.Type))
			}

			continue
		}
		for _, name := range field.Names {
			if name.IsExported() {
				lines = append(lines, "type "+owner+" field "+name.Name+" "+show(files, field.Type))
			}
		}
	}

	return lines
}

func methodLines(files *token.FileSet, owner string, methods *ast.FieldList) []string {
	var lines []string
	for _, method := range methods.List {
		if len(method.Names) == 0 {
			lines = append(lines, "type "+owner+" embeds "+show(files, method.Type))

			continue
		}

		function, ok := method.Type.(*ast.FuncType)
		if !ok || !method.Names[0].IsExported() {
			continue
		}
		signature := strings.TrimPrefix(show(files, function), "func")
		lines = append(lines, "type "+owner+" method "+method.Names[0].Name+signature)
	}

	return lines
}

func typeParams(files *token.FileSet, params *ast.FieldList) string {
	var parts []string
	for _, param := range params.List {
		var names []string
		for _, name := range param.Names {
			names = append(names, name.Name)
		}
		parts = append(parts, strings.Join(names, ", ")+" "+show(files, param.Type))
	}

	return "[" + strings.Join(parts, ", ") + "]"
}

// exportedType is whether a receiver or an embedded type names an exported type.
func exportedType(expr ast.Expr) bool {
	switch expr := expr.(type) {
	case *ast.StarExpr:
		return exportedType(expr.X)
	case *ast.IndexExpr:
		return exportedType(expr.X)
	case *ast.IndexListExpr:
		return exportedType(expr.X)
	case *ast.SelectorExpr:
		return expr.Sel.IsExported()
	case *ast.Ident:
		return expr.IsExported()
	}

	return false
}

func show(files *token.FileSet, node ast.Node) string {
	var text bytes.Buffer
	if err := printer.Fprint(&text, files, node); err != nil {
		return "?"
	}

	return strings.Join(strings.Fields(text.String()), " ")
}
