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
	"os"
	"path"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
)

// Lines are the exported names of the packages a program imports under root: those
// outside internal, tools, examples, games and testdata folders, and no command.
// Every file counts, whatever its build constraint, so the list is the same on each
// system.
func Lines(root string) ([]string, error) {
	seen := map[string]bool{}
	reader := newReader(root)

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

		lines, err := reader.fileLines(name)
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
	return missingFrom(written, found), missingFrom(found, written)
}

// missingFrom are the lines of have that list lacks, sorted.
func missingFrom(list, have []string) []string {
	held := make(map[string]bool, len(list))
	for _, line := range list {
		held[line] = true
	}

	var missing []string
	for _, line := range have {
		if !held[line] {
			missing = append(missing, line)
		}
	}
	slices.Sort(missing)

	return missing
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

// reader reads the files of a module, and the internal packages that its aliases name.
type reader struct {
	root     string
	module   string
	files    *token.FileSet
	internal map[string]*internalPackage
}

// internalPackage holds the declarations of an internal package that an alias of a
// public package names.
type internalPackage struct {
	types   map[string]*ast.TypeSpec
	methods map[string][]*ast.FuncDecl
}

func newReader(root string) *reader {
	return &reader{
		root:     root,
		module:   modulePath(root),
		files:    token.NewFileSet(),
		internal: map[string]*internalPackage{},
	}
}

// modulePath is the module's name in its go.mod, empty with none.
func modulePath(root string) string {
	text, err := os.ReadFile(filepath.Join(root, "go.mod"))
	if err != nil {
		return ""
	}

	for line := range strings.SplitSeq(string(text), "\n") {
		if name, found := strings.CutPrefix(line, "module "); found {
			return strings.TrimSpace(name)
		}
	}

	return ""
}

func (r *reader) fileLines(name string) ([]string, error) {
	file, err := parser.ParseFile(r.files, name, nil, parser.SkipObjectResolution)
	if err != nil {
		return nil, err
	}
	if file.Name.Name == "main" {
		return nil, nil
	}

	folder, err := filepath.Rel(r.root, filepath.Dir(name))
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
			lines = append(lines, funcLines(r.files, decl)...)
		case *ast.GenDecl:
			lines = append(lines, r.genLines(file, decl)...)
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

func (r *reader) genLines(file *ast.File, decl *ast.GenDecl) []string {
	var lines []string
	for _, spec := range decl.Specs {
		switch spec := spec.(type) {
		case *ast.ValueSpec:
			lines = append(lines, valueLines(r.files, decl.Tok, spec)...)
		case *ast.TypeSpec:
			lines = append(lines, typeLines(r.files, spec)...)
			lines = append(lines, r.aliasLines(file, spec)...)
		}
	}

	return lines
}

// aliasLines are the members of the internal type that an exported alias names, under
// the alias's own name: a program reaches them there, and nowhere else.
func (r *reader) aliasLines(file *ast.File, spec *ast.TypeSpec) []string {
	if !spec.Assign.IsValid() || !spec.Name.IsExported() {
		return nil
	}

	selector, ok := spec.Type.(*ast.SelectorExpr)
	if !ok {
		return nil
	}
	local, ok := selector.X.(*ast.Ident)
	if !ok {
		return nil
	}

	inner := r.internalPackageNamed(file, local.Name)
	if inner == nil {
		return nil
	}

	var lines []string
	owner := spec.Name.Name
	if target, found := inner.types[selector.Sel.Name]; found {
		switch kind := target.Type.(type) {
		case *ast.StructType:
			lines = append(lines, fieldLines(r.files, owner, kind.Fields)...)
		case *ast.InterfaceType:
			lines = append(lines, methodLines(r.files, owner, kind.Methods)...)
		}
	}
	for _, method := range inner.methods[selector.Sel.Name] {
		lines = append(lines, aliasMethodLine(r.files, owner, method))
	}

	return lines
}

// aliasMethodLine is a method of an internal type written with the alias's name.
func aliasMethodLine(files *token.FileSet, owner string, method *ast.FuncDecl) string {
	receiver := method.Recv.List[0].Type
	text := "func (" + receiverText(receiver, owner) + ") " + method.Name.Name +
		strings.TrimPrefix(show(files, method.Type), "func")

	return text
}

// receiverText is a receiver's type with the name of the alias in place of the
// internal type's.
func receiverText(receiver ast.Expr, owner string) string {
	if star, pointer := receiver.(*ast.StarExpr); pointer {
		return "*" + receiverText(star.X, owner)
	}

	return owner
}

// internalPackageNamed is the internal package a file imports as local, nil for a
// package that a program may import itself or one outside the module.
func (r *reader) internalPackageNamed(file *ast.File, local string) *internalPackage {
	for _, spec := range file.Imports {
		imported, err := strconv.Unquote(spec.Path.Value)
		if err != nil {
			continue
		}
		if importedAs(spec, imported) != local {
			continue
		}

		inside, found := strings.CutPrefix(imported, r.module+"/")
		if !found || r.module == "" || !slices.Contains(strings.Split(inside, "/"), "internal") {
			return nil
		}

		return r.internalPackageAt(filepath.Join(r.root, filepath.FromSlash(inside)))
	}

	return nil
}

func importedAs(spec *ast.ImportSpec, imported string) string {
	if spec.Name != nil {
		return spec.Name.Name
	}

	return path.Base(imported)
}

// internalPackageAt reads the declarations of the package in a folder, once.
func (r *reader) internalPackageAt(folder string) *internalPackage {
	if held, found := r.internal[folder]; found {
		return held
	}

	read := &internalPackage{
		types:   map[string]*ast.TypeSpec{},
		methods: map[string][]*ast.FuncDecl{},
	}
	r.internal[folder] = read

	entries, err := os.ReadDir(folder)
	if err != nil {
		return read
	}
	for _, entry := range entries {
		name := entry.Name()
		if entry.IsDir() || !strings.HasSuffix(name, ".go") || strings.HasSuffix(name, "_test.go") {
			continue
		}

		file, parsed := parser.ParseFile(r.files, filepath.Join(folder, name), nil, parser.SkipObjectResolution)
		if parsed != nil {
			continue
		}
		read.add(file)
	}

	return read
}

func (p *internalPackage) add(file *ast.File) {
	for _, decl := range file.Decls {
		switch decl := decl.(type) {
		case *ast.GenDecl:
			for _, spec := range decl.Specs {
				if spec, ok := spec.(*ast.TypeSpec); ok {
					p.types[spec.Name.Name] = spec
				}
			}
		case *ast.FuncDecl:
			if decl.Recv != nil && decl.Name.IsExported() {
				owner := receiverName(decl.Recv.List[0].Type)
				p.methods[owner] = append(p.methods[owner], decl)
			}
		}
	}
}

// receiverName is the name of the type a method belongs to.
func receiverName(receiver ast.Expr) string {
	switch receiver := receiver.(type) {
	case *ast.StarExpr:
		return receiverName(receiver.X)
	case *ast.IndexExpr:
		return receiverName(receiver.X)
	case *ast.IndexListExpr:
		return receiverName(receiver.X)
	case *ast.Ident:
		return receiver.Name
	}

	return ""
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
