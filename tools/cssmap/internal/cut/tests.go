package cut

import (
	"go/ast"
	"go/importer"
	"go/parser"
	"go/token"
	"go/types"
	"path/filepath"
	"slices"
	"strings"
)

// Test is a test, a benchmark, a fuzz test or an example of the package.
type Test struct {
	Name string
	File string
	// Names are the package's declarations it names, by itself or through the
	// helpers of the tests it calls, in the order of the package.
	Names []*Decl
}

// Tests are those of a package.
type Tests struct {
	All []Test
	// Files are the names of the test files, those that hold helpers alone too.
	Files []string
	// Unread counts what the type checker refused: what it names is missing.
	Unread int
}

// LoadTests reads the tests of dir, where pkg is, at importPath.
func LoadTests(dir, importPath string, pkg *Package) (*Tests, error) {
	r := &testReader{
		files: token.NewFileSet(),
		info: &types.Info{
			Defs:       map[*ast.Ident]types.Object{},
			Uses:       map[*ast.Ident]types.Object{},
			Selections: map[*ast.SelectorExpr]*types.Selection{},
		},
		fields: map[string]*Decl{},
		decls:  map[string]*Decl{},
		helped: map[types.Object]*piece{},
		read:   &Tests{},
	}
	for _, d := range pkg.Decls {
		r.decls[d.Name] = d
		for _, name := range d.Also {
			r.decls[name] = d
		}
	}
	if err := r.parse(dir); err != nil {
		return nil, err
	}

	r.importer = importer.ForCompiler(r.files, "source", nil)
	r.path = importPath
	r.pkg = r.check(importPath, r.inside)
	r.check(importPath+"_test", r.outside)

	for _, f := range slices.Concat(r.inside, r.outside) {
		r.cutUp(f)
	}
	for _, p := range r.pieces {
		if p.test != "" {
			r.read.All = append(r.read.All, Test{Name: p.test, File: p.file, Names: r.named(p, pkg)})
		}
	}

	return r.read, nil
}

// testReader holds the tests of a package while they are read.
type testReader struct {
	files    *token.FileSet
	info     *types.Info
	importer types.Importer
	// inside is the package with the tests inside it, outside the tests outside.
	inside, outside []*ast.File
	// path is where pkg is, the package with the tests inside it.
	path string
	pkg  *types.Package
	// decls are the package's declarations by name.
	decls map[string]*Decl
	// fields are the private fields of the package's types the tests read,
	// by "Type.field": no declaration of the package's, but a way into what
	// the type keeps private, so each counts as one.
	fields map[string]*Decl
	// pieces are the declarations of the test files, helped each by what it
	// declares.
	pieces []*piece
	helped map[types.Object]*piece
	read   *Tests
}

// piece is a declaration of a test file.
type piece struct {
	file string
	// test is its name when it is a test, "" for a helper.
	test string
	node ast.Node
}

func (r *testReader) parse(dir string) error {
	paths, err := filepath.Glob(filepath.Join(dir, "*.go"))
	if err != nil {
		return err
	}

	for _, path := range paths {
		f, wrong := parser.ParseFile(r.files, path, nil, parser.SkipObjectResolution)
		if wrong != nil {
			return wrong
		}
		if strings.HasSuffix(path, "_test.go") {
			r.read.Files = append(r.read.Files, filepath.Base(path))
		}
		if strings.HasSuffix(f.Name.Name, "_test") {
			r.outside = append(r.outside, f)
			continue
		}
		r.inside = append(r.inside, f)
	}

	return nil
}

// check types files and goes on past what it refuses: the tests of every system
// and tag are read together, and some hold the same helper.
func (r *testReader) check(path string, files []*ast.File) *types.Package {
	checker := types.Config{
		Importer: r,
		Error:    func(error) { r.read.Unread++ },
	}
	pkg, _ := checker.Check(path, r.files, files, r.info)

	return pkg
}

// Import gives the tests outside the package the one that was just checked, with
// what its tests export to them.
func (r *testReader) Import(path string) (*types.Package, error) {
	if path == r.path && r.pkg != nil {
		return r.pkg, nil
	}

	return r.importer.Import(path)
}

// cutUp notes the declarations of f, a test file.
func (r *testReader) cutUp(f *ast.File) {
	file := filepath.Base(r.files.Position(f.Pos()).Filename)
	if !strings.HasSuffix(file, "_test.go") {
		return
	}

	for _, d := range f.Decls {
		if function, ok := d.(*ast.FuncDecl); ok {
			p := &piece{file: file, node: d}
			if function.Recv == nil && isTest(function.Name.Name) {
				p.test = function.Name.Name
			}
			r.note(p, function.Name)
			continue
		}
		general, ok := d.(*ast.GenDecl)
		if !ok {
			continue
		}
		for _, s := range general.Specs {
			switch s := s.(type) {
			case *ast.TypeSpec:
				r.note(&piece{file: file, node: s}, s.Name)
			case *ast.ValueSpec:
				r.note(&piece{file: file, node: s}, s.Names...)
			}
		}
	}
}

func (r *testReader) note(p *piece, declares ...*ast.Ident) {
	r.pieces = append(r.pieces, p)
	for _, id := range declares {
		if o := r.info.Defs[id]; o != nil {
			r.helped[o] = p
		}
	}
}

// isTest reports whether go test runs a function of this name.
func isTest(name string) bool {
	for _, kind := range []string{"Test", "Benchmark", "Fuzz", "Example"} {
		if strings.HasPrefix(name, kind) && name != "TestMain" {
			return true
		}
	}

	return false
}

// named are the declarations of pkg that p names, and those its helpers do.
func (r *testReader) named(p *piece, pkg *Package) []*Decl {
	seen := map[*piece]bool{p: true}
	found := map[*Decl]bool{}
	var fields []*Decl
	for next := []*piece{p}; len(next) > 0; next = next[1:] {
		ast.Inspect(next[0].node, func(n ast.Node) bool {
			if sel, isSelector := n.(*ast.SelectorExpr); isSelector {
				if f := r.privateField(sel); f != nil && !found[f] {
					found[f] = true
					fields = append(fields, f)
				}

				return true
			}
			id, ok := n.(*ast.Ident)
			if !ok {
				return true
			}
			o := origin(r.info.Uses[id])
			if helper := r.helped[o]; o != nil && helper != nil && !seen[helper] {
				seen[helper] = true
				next = append(next, helper)
			}
			if d := r.decls[declaredName(o, r.path)]; d != nil {
				found[d] = true
			}

			return true
		})
	}
	named := slices.DeleteFunc(slices.Clone(pkg.Decls), func(d *Decl) bool { return !found[d] })
	slices.SortFunc(fields, func(a, b *Decl) int { return strings.Compare(a.Name, b.Name) })

	return append(named, fields...)
}

// privateField is the field sel reads when it is a private field of a type the
// package declares, as a Decl named "Type.field" in the type's file; nil for
// any other selection. A test reading one reaches what the type keeps private
// as surely as by naming a private function.
func (r *testReader) privateField(sel *ast.SelectorExpr) *Decl {
	selection := r.info.Selections[sel]
	if selection == nil || selection.Kind() != types.FieldVal || selection.Obj().Exported() {
		return nil
	}
	receiver := selection.Recv()
	if pointer, isPointer := receiver.(*types.Pointer); isPointer {
		receiver = pointer.Elem()
	}
	named, isNamed := receiver.(*types.Named)
	if !isNamed {
		return nil
	}
	owner := r.decls[declaredName(named.Obj(), r.path)]
	if owner == nil {
		return nil
	}
	name := owner.Name + "." + selection.Obj().Name()
	if f, known := r.fields[name]; known {
		return f
	}
	f := &Decl{Name: name, File: owner.File, Engine: owner.Engine, Of: owner}
	r.fields[name] = f

	return f
}

// declaredName is the name of the declaration of o as a Decl's, a method's
// behind its type's; "" for what the package at path does not declare itself.
func declaredName(o types.Object, path string) string {
	if o == nil || o.Pkg() == nil || o.Pkg().Path() != path {
		return ""
	}
	if o.Parent() == o.Pkg().Scope() {
		return o.Name()
	}

	function, ok := o.(*types.Func)
	if !ok || function.Signature().Recv() == nil {
		return ""
	}
	on := function.Signature().Recv().Type()
	if pointer, isPointer := on.(*types.Pointer); isPointer {
		on = pointer.Elem()
	}
	if named, isNamed := on.(*types.Named); isNamed {
		return named.Obj().Name() + "." + o.Name()
	}

	return ""
}
