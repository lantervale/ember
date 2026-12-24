// Package cut reads how the declarations of one package name each other,
// and tells what stops each file from moving to the package it is
// destined to.
package cut

import (
	"fmt"
	"go/ast"
	"go/importer"
	"go/parser"
	"go/token"
	"go/types"
	"path"
	"path/filepath"
	"slices"
	"strings"
)

// Package is a package read from its source, its tests left out.
type Package struct {
	Files []File
	Decls []*Decl
	// Exported are the names the package gives others, in order, with what
	// declares each. A method is not one: it goes where its type goes.
	Exported []Name
	// Rows are the longhands' entries in the property table.
	Rows []Row
}

// Name is an exported name.
type Name struct {
	Name string
	Decl *Decl
}

// File is a file of the package.
type File struct {
	Name  string
	Lines int
	// TokenFree is whether it names no token type.
	TokenFree bool
}

// Decl is a function, a method, a type, a constant or a variable declared
// by the package.
type Decl struct {
	// Name is the declared name, a method's behind its type's: "Sheet.Text".
	Name string
	// Also are the other names one line or one iota block declares with it.
	Also []string
	File string
	// Token is whether it names a token type.
	Token bool
	// Engine is whether it names a type of the engine.
	Engine bool
	// Constant is whether it is constants alone, which a copy sets free.
	Constant bool
	// Of is the type a method is declared on, nil for the rest.
	Of *Decl
	// Names are the package's other declarations it names, each once, in the
	// order of the package.
	Names []*Decl
	// Internal are the internal packages it takes something from, by their
	// last name.
	Internal []string
	// Taken are the names it takes of the engine's own package, each once,
	// constants left out.
	Taken []Taken
}

// Taken is a name of the engine's own package, a method's behind its type's,
// and the file that declares it.
type Taken struct {
	Name, File string
}

// Marks are the names of the types that tell the two halves of the package
// apart.
type Marks struct {
	// Tokens hold the text of the language, Engine the work on elements.
	Tokens, Engine []string
	// EnginePath is the import path of the package the engine's files moved to.
	EnginePath string
}

// Load reads the package of dir, whose import path is importPath.
func Load(dir, importPath string, marks Marks) (*Package, error) {
	r := &reader{
		files: token.NewFileSet(),
		marks: marks,
		info: &types.Info{
			Defs:  map[*ast.Ident]types.Object{},
			Uses:  map[*ast.Ident]types.Object{},
			Types: map[ast.Expr]types.TypeAndValue{},
		},
		of: map[types.Object]*Decl{},
	}
	parsed, err := r.parse(dir)
	if err != nil {
		return nil, err
	}

	checker := types.Config{Importer: importer.ForCompiler(r.files, "source", nil)}
	if r.pkg, err = checker.Check(importPath, r.files, parsed, r.info); err != nil {
		return nil, fmt.Errorf("%s does not type-check: %w", dir, err)
	}

	p := &Package{}
	for _, f := range parsed {
		p.Files = append(p.Files, r.file(f))
		r.declare(f)
	}
	for i := range r.sources {
		r.follow(&r.sources[i])
		p.Decls = append(p.Decls, r.sources[i].decl)
	}
	p.Exported = r.exported()
	p.Rows = r.rows()

	return p, nil
}

// reader holds the package while it is read.
type reader struct {
	files *token.FileSet
	marks Marks
	pkg   *types.Package
	info  *types.Info
	// of finds a declaration by what it declares.
	of      map[types.Object]*Decl
	sources []source
}

// source is a declaration and its syntax.
type source struct {
	decl *Decl
	node ast.Node
	// on is the name of the type a method is declared on.
	on *ast.Ident
}

func (r *reader) parse(dir string) ([]*ast.File, error) {
	paths, err := filepath.Glob(filepath.Join(dir, "*.go"))
	if err != nil {
		return nil, err
	}

	var parsed []*ast.File
	for _, p := range paths {
		if strings.HasSuffix(p, "_test.go") {
			continue
		}
		f, wrong := parser.ParseFile(r.files, p, nil, parser.SkipObjectResolution)
		if wrong != nil {
			return nil, wrong
		}
		parsed = append(parsed, f)
	}
	if len(parsed) == 0 {
		return nil, fmt.Errorf("%s holds no Go file", dir)
	}

	return parsed, nil
}

// exported are the package's exported names, in alphabetical order.
func (r *reader) exported() []Name {
	var exported []Name
	scope := r.pkg.Scope()
	for _, name := range scope.Names() {
		if ast.IsExported(name) {
			exported = append(exported, Name{Name: name, Decl: r.of[scope.Lookup(name)]})
		}
	}

	return exported
}

func (r *reader) file(f *ast.File) File {
	return File{
		Name:      r.name(f),
		Lines:     r.files.File(f.Pos()).LineCount(),
		TokenFree: !names(f, r.marks.Tokens),
	}
}

func (r *reader) name(n ast.Node) string {
	return filepath.Base(r.files.Position(n.Pos()).Filename)
}

// names reports whether n names one of wanted, types of the package: a method
// called by such a name is another's, as encoding/xml's Decoder.Token.
func names(n ast.Node, wanted []string) bool {
	found := false
	methods := map[*ast.Ident]bool{}
	ast.Inspect(n, func(n ast.Node) bool {
		if method := calledMethod(n); method != nil {
			methods[method] = true
		}

		id, isName := n.(*ast.Ident)
		if isName && !methods[id] && slices.Contains(wanted, id.Name) {
			found = true
		}

		return !found
	})

	return found
}

// calledMethod is the name n calls on a value or a package, nil where n is no such
// call.
func calledMethod(n ast.Node) *ast.Ident {
	call, isCall := n.(*ast.CallExpr)
	if !isCall {
		return nil
	}
	on, isSelector := call.Fun.(*ast.SelectorExpr)
	if !isSelector {
		return nil
	}

	return on.Sel
}

// declare notes the declarations of f.
func (r *reader) declare(f *ast.File) {
	for _, d := range f.Decls {
		switch d := d.(type) {
		case *ast.FuncDecl:
			r.function(d)
		case *ast.GenDecl:
			r.general(d)
		}
	}
}

func (r *reader) function(d *ast.FuncDecl) {
	name := d.Name.Name
	var on *ast.Ident
	if d.Recv != nil {
		on = receiver(d.Recv.List[0].Type)
	}
	if on != nil {
		name = on.Name + "." + name
	}

	r.add(name, d, on, d.Name)
}

// receiver is the name of the type a method's receiver is of.
func receiver(e ast.Expr) *ast.Ident {
	for {
		switch t := e.(type) {
		case *ast.StarExpr:
			e = t.X
		case *ast.IndexExpr:
			e = t.X
		case *ast.IndexListExpr:
			e = t.X
		case *ast.ParenExpr:
			e = t.X
		case *ast.Ident:
			return t
		default:
			return nil
		}
	}
}

// general notes the types and the values of d. The constants of one iota
// block are one declaration: they can only move together.
func (r *reader) general(d *ast.GenDecl) {
	if d.Tok == token.CONST && usesIota(d) {
		var all []*ast.Ident
		for _, s := range d.Specs {
			if values, ok := s.(*ast.ValueSpec); ok {
				all = append(all, values.Names...)
			}
		}
		r.add(firstNamed(all), d, nil, all...)
		return
	}

	for _, s := range d.Specs {
		switch s := s.(type) {
		case *ast.TypeSpec:
			r.add(s.Name.Name, s, nil, s.Name)
		case *ast.ValueSpec:
			r.add(firstNamed(s.Names), s, nil, s.Names...)
		}
	}
}

func usesIota(d *ast.GenDecl) bool {
	found := false
	ast.Inspect(d, func(n ast.Node) bool {
		if id, ok := n.(*ast.Ident); ok && id.Name == "iota" {
			found = true
		}
		return !found
	})

	return found
}

// firstNamed is the first of names that is not blank.
func firstNamed(names []*ast.Ident) string {
	for _, n := range names {
		if n.Name != "_" {
			return n.Name
		}
	}

	return "_"
}

func (r *reader) add(name string, node ast.Node, on *ast.Ident, declares ...*ast.Ident) {
	d := &Decl{
		Name:     name,
		File:     r.name(node),
		Token:    names(node, r.marks.Tokens),
		Engine:   names(node, r.marks.Engine),
		Constant: r.constants(declares),
	}
	for _, id := range declares {
		if on == nil && id.Name != name && id.Name != "_" {
			d.Also = append(d.Also, id.Name)
		}
		if o := r.info.Defs[id]; o != nil {
			r.of[o] = d
		}
	}
	r.sources = append(r.sources, source{decl: d, node: node, on: on})
}

// constants reports whether names are those of constants.
func (r *reader) constants(names []*ast.Ident) bool {
	for _, id := range names {
		if _, ok := r.info.Defs[id].(*types.Const); !ok {
			return false
		}
	}

	return true
}

// follow fills in what the declaration of s names.
func (r *reader) follow(s *source) {
	if s.on != nil {
		s.decl.Of = r.of[r.info.Uses[s.on]]
	}

	named := map[*Decl]bool{}
	ast.Inspect(s.node, func(n ast.Node) bool {
		id, ok := n.(*ast.Ident)
		if !ok {
			return true
		}
		o := origin(r.info.Uses[id])
		if o == nil || o.Pkg() == nil {
			return true
		}
		if o.Pkg() != r.pkg {
			s.decl.takes(o.Pkg().Path())
			r.takesOfEngine(s.decl, o)
			return true
		}
		if d := r.of[o]; d != nil && d != s.decl {
			named[d] = true
		}
		return true
	})

	for i := range r.sources {
		if d := r.sources[i].decl; named[d] {
			s.decl.Names = append(s.decl.Names, d)
		}
	}
	slices.Sort(s.decl.Internal)
}

// origin is what o was declared as: a method or a field of a generic type
// has an object for each type it is made with.
func origin(o types.Object) types.Object {
	switch o := o.(type) {
	case *types.Func:
		return o.Origin()
	case *types.Var:
		return o.Origin()
	}

	return o
}

// takesOfEngine notes that d names o, when the engine's own package declares it.
// A field counts with its type.
func (r *reader) takesOfEngine(d *Decl, o types.Object) {
	if o.Pkg().Path() != r.marks.EnginePath {
		return
	}
	name := o.Name()
	switch o := o.(type) {
	case *types.Const:
		return
	case *types.Var:
		if o.IsField() {
			return
		}
	case *types.Func:
		if on := receiverOf(o); on != "" {
			name = on + "." + name
		}
	}

	declared := r.files.Position(o.Pos()).Filename
	one := Taken{Name: name, File: filepath.Base(declared)}
	if !slices.Contains(d.Taken, one) {
		d.Taken = append(d.Taken, one)
	}
}

// receiverOf is the name of the type f is a method of, "" for a function.
func receiverOf(f *types.Func) string {
	on := f.Signature().Recv()
	if on == nil {
		return ""
	}
	t := on.Type()
	if pointed, isPointer := t.(*types.Pointer); isPointer {
		t = pointed.Elem()
	}
	named, isNamed := t.(*types.Named)
	if !isNamed {
		return ""
	}

	return named.Obj().Name()
}

// takes notes that d names something of the package at importPath, when it
// is internal.
func (d *Decl) takes(importPath string) {
	if !strings.Contains(importPath+"/", "/internal/") {
		return
	}
	if name := path.Base(importPath); !slices.Contains(d.Internal, name) {
		d.Internal = append(d.Internal, name)
	}
}
