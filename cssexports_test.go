package ember_test

import (
	"fmt"
	"go/ast"
	"go/importer"
	"go/parser"
	"go/token"
	"go/types"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// stylePackagePath is the engine's style package, which is not public.
const stylePackagePath = emberModule + "internal/cascade"

// TestTheLanguagePassesNoEngineNameOn reads what css exports, and what ui
// exports: the signatures of its functions and methods, the exported fields of
// its types and the types of its variables, through pointers, slices, maps,
// channels, interfaces and aliases, the constraints of type parameters, the
// terms of a union and the fields a type embeds, exported or not. It fails on a
// type of internal/cascade among them: one given again there would be public,
// and a program outside the module could not make its value (decision 0301). A
// type of the package is read once; a type of another package is left to that
// package.
func TestTheLanguagePassesNoEngineNameOn(t *testing.T) {
	for _, folder := range []string{"css", "ui"} {
		t.Run(folder, func(t *testing.T) {
			pkg := typeCheckedFolder(t, folder)

			for _, fault := range engineTypesIn(pkg, stylePackagePath) {
				t.Error(fault)
			}
		})
	}
}

// typeCheckedFolder type-checks the Go files of folder, its tests apart, from
// source.
func typeCheckedFolder(t *testing.T, folder string) *types.Package {
	t.Helper()
	files := token.NewFileSet()
	names, err := filepath.Glob(filepath.Join(folder, "*.go"))
	if err != nil {
		t.Fatal(err)
	}
	var parsed []*ast.File
	for _, name := range names {
		if strings.HasSuffix(name, "_test.go") {
			continue
		}
		f, parseErr := parser.ParseFile(files, name, nil, parser.SkipObjectResolution)
		if parseErr != nil {
			t.Fatal(parseErr)
		}
		parsed = append(parsed, f)
	}
	config := types.Config{Importer: importer.ForCompiler(files, "source", nil)}
	pkg, err := config.Check(emberModule+folder, files, parsed, nil)
	if err != nil {
		t.Fatal(err)
	}

	return pkg
}

// engineTypesIn are the faults of pkg's exports: each place a type of the
// package at path shows, as "css.Name shows cascade.Type".
func engineTypesIn(pkg *types.Package, path string) []string {
	walk := &exportWalk{pkg: pkg, path: path, seen: map[*types.Named]bool{}}
	scope := pkg.Scope()
	for _, name := range scope.Names() {
		obj := scope.Lookup(name)
		if !obj.Exported() {
			continue
		}
		at := pkg.Name() + "." + name
		switch o := obj.(type) {
		case *types.TypeName:
			walk.typeName(o, at)
		case *types.Func:
			walk.visit(o.Type(), at)
		case *types.Var:
			walk.visit(o.Type(), at)
		}
	}

	return walk.faults
}

// exportWalk reads the types pkg exports, each named type of pkg once.
type exportWalk struct {
	pkg    *types.Package
	path   string
	seen   map[*types.Named]bool
	faults []string
}

// typeName reads an exported type of the package: an alias of a type of the
// engine is a fault of its own; a named type is read as visit reads it.
func (w *exportWalk) typeName(o *types.TypeName, at string) {
	if o.IsAlias() {
		w.visit(o.Type(), at)
		return
	}
	named, ok := o.Type().(*types.Named)
	if !ok {
		return
	}
	w.named(named, at)
}

// named reads a named type of the package once: its underlying type and the
// signatures of its exported methods.
func (w *exportWalk) named(named *types.Named, at string) {
	if w.seen[named] {
		return
	}
	w.seen[named] = true
	w.visitTypeParams(named.TypeParams(), at)
	w.visit(named.Underlying(), at)
	for i := range named.NumMethods() {
		method := named.Method(i)
		if method.Exported() {
			w.visit(method.Type(), at+"."+method.Name())
		}
	}
}

// visit reads t, a type shown at at, and the types it is made of.
func (w *exportWalk) visit(t types.Type, at string) {
	switch typ := types.Unalias(t).(type) {
	case *types.Named:
		w.visitNamed(typ, at)
	case *types.Pointer:
		w.visit(typ.Elem(), at)
	case *types.Slice:
		w.visit(typ.Elem(), at)
	case *types.Array:
		w.visit(typ.Elem(), at)
	case *types.Chan:
		w.visit(typ.Elem(), at)
	case *types.Map:
		w.visit(typ.Key(), at)
		w.visit(typ.Elem(), at)
	case *types.Signature:
		w.visitTypeParams(typ.TypeParams(), at)
		w.visitTuple(typ.Params(), at)
		w.visitTuple(typ.Results(), at)
	case *types.Struct:
		for i := range typ.NumFields() {
			field := typ.Field(i)
			if field.Exported() || field.Embedded() {
				w.visit(field.Type(), at+"."+field.Name())
			}
		}
	case *types.Interface:
		for i := range typ.NumMethods() {
			w.visit(typ.Method(i).Type(), at+"."+typ.Method(i).Name())
		}
		for i := range typ.NumEmbeddeds() {
			w.visit(typ.EmbeddedType(i), at)
		}
	case *types.Union:
		for i := range typ.Len() {
			w.visit(typ.Term(i).Type(), at)
		}
	}
}

// visitNamed reads a named type: a fault for one of the engine, the type's own
// reading for one of the package, nothing for another package's.
func (w *exportWalk) visitNamed(named *types.Named, at string) {
	owner := named.Obj().Pkg()
	if owner == nil {
		return
	}
	switch owner.Path() {
	case w.path:
		fault := fmt.Sprintf("%s shows %s.%s, a name of the engine", at, owner.Name(), named.Obj().Name())
		if !slices.Contains(w.faults, fault) {
			w.faults = append(w.faults, fault)
		}
	case w.pkg.Path():
		w.named(named, at)
	}
}

// visitTypeParams reads the constraint of each type parameter.
func (w *exportWalk) visitTypeParams(params *types.TypeParamList, at string) {
	for i := range params.Len() {
		w.visit(params.At(i).Constraint(), at)
	}
}

// visitTuple reads each type of a signature's parameters or results.
func (w *exportWalk) visitTuple(tuple *types.Tuple, at string) {
	for i := range tuple.Len() {
		w.visit(tuple.At(i).Type(), at)
	}
}
