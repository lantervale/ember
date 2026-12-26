package ember_test

import (
	"go/ast"
	"go/importer"
	"go/parser"
	"go/token"
	"go/types"
	"maps"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"testing"
)

// contractFile lists the names of the engine the stylesheet language may use:
// the contract of decision 0301, one name a line, a method after its type.
const contractFile = "internal/cascade/contract.txt"

// contractRecord is the decision that agrees each name of the contract.
const contractRecord = "docs/99-decisions/0301-*.md"

// cascadePackage is the engine's style package, whose exported names the
// contract lists.
const cascadePackage = emberModule + "internal/cascade"

// contractFolder holds the stylesheet language, whose code the contract binds;
// its tests may reach past it.
const contractFolder = "css"

// TestTheLanguageTakesTheContractAlone type-checks the language and compares
// the names of the engine its code uses with the contract's file: one more is a
// widening of the border, agreed in the record first (decision 0301); one the
// language no longer uses leaves the file.
func TestTheLanguageTakesTheContractAlone(t *testing.T) {
	agreed := readContract(t)
	taken := namesTaken(t, contractFolder, cascadePackage)

	for _, name := range taken {
		if !slices.Contains(agreed, name) {
			t.Errorf("%s names %s of the engine, which the contract of decision 0301 does not list", contractFolder, name)
		}
	}
	for _, name := range agreed {
		if !slices.Contains(taken, name) {
			t.Errorf("%s lists %s, which the language no longer uses", contractFile, name)
		}
	}
}

// TestTheContractIsTheRecords holds the contract's file to decision 0301: as
// many names as the record says, each named in it.
func TestTheContractIsTheRecords(t *testing.T) {
	records, err := filepath.Glob(filepath.FromSlash(contractRecord))
	if err != nil || len(records) != 1 {
		t.Fatalf("decision 0301, the contract's record: %v, %v", records, err)
	}
	text, err := os.ReadFile(records[0])
	if err != nil {
		t.Fatal(err)
	}
	record := string(text)
	agreed := readContract(t)

	counted := regexp.MustCompile(`The contract is these (\d+) names`).FindStringSubmatch(record)
	if counted == nil {
		t.Fatal("the record says how many names the contract is")
	}
	if counted[1] != strconv.Itoa(len(agreed)) {
		t.Errorf("the record says %s names, %s holds %d", counted[1], contractFile, len(agreed))
	}
	for _, name := range agreed {
		for part := range strings.SplitSeq(name, ".") {
			if !strings.Contains(record, "`"+part+"`") {
				t.Errorf("%s is in %s and not in the record", name, contractFile)
			}
		}
	}
}

// readContract reads the contract's file: a name a line, # a comment, each once.
func readContract(t *testing.T) []string {
	t.Helper()
	text, err := os.ReadFile(filepath.FromSlash(contractFile))
	if err != nil {
		t.Fatal(err)
	}
	var names []string
	for line := range strings.SplitSeq(string(text), "\n") {
		name, _, _ := strings.Cut(line, "#")
		name = strings.TrimSpace(name)
		if name == "" {
			continue
		}
		if slices.Contains(names, name) {
			t.Errorf("%s lists %s twice", contractFile, name)
		}
		names = append(names, name)
	}

	return names
}

// namesTaken are the names of the package at path that the code of folder
// uses, its tests left out, sorted: a function, type or variable by its name;
// a method after its type, the type counted with it; a field, or a method of
// an interface, as the type alone; constants left out, as the record leaves
// them.
func namesTaken(t *testing.T, folder, path string) []string {
	t.Helper()
	_, info := checkLanguage(t, folder)

	taken := map[string]bool{}
	for _, obj := range info.Uses {
		if obj.Pkg() == nil || obj.Pkg().Path() != path {
			continue
		}
		for _, name := range takenNames(obj) {
			taken[name] = true
		}
	}
	for _, sel := range info.Selections {
		for _, name := range takenOfSelection(sel, path) {
			taken[name] = true
		}
	}

	return slices.Sorted(maps.Keys(taken))
}

// checkLanguage type-checks the code of folder, its tests apart, from source.
func checkLanguage(t *testing.T, folder string) (*types.Package, *types.Info) {
	t.Helper()
	files := token.NewFileSet()
	parsed := parseFolder(t, files, folder)
	info := &types.Info{
		Uses:       map[*ast.Ident]types.Object{},
		Selections: map[*ast.SelectorExpr]*types.Selection{},
	}
	config := types.Config{Importer: importer.ForCompiler(files, "source", nil)}
	pkg, err := config.Check(emberModule+folder, files, parsed, info)
	if err != nil {
		t.Fatal(err)
	}

	return pkg, info
}

// parseFolder parses the Go files of folder but its tests, whatever their
// build tags.
func parseFolder(t *testing.T, files *token.FileSet, folder string) []*ast.File {
	t.Helper()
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

	return parsed
}

// takenNames are the contract's names for a use of obj, a name of the engine's
// package: its own for a function, a type or a variable at the package's
// level; none for a constant, a method or a field, which takenOfSelection
// counts with their type.
func takenNames(obj types.Object) []string {
	switch o := obj.(type) {
	case *types.Const:
		return nil
	case *types.Func:
		if o.Signature().Recv() != nil {
			return nil
		}
	case *types.Var:
		if o.IsField() {
			return nil
		}
	case *types.TypeName:
	default:
		return nil
	}
	if obj.Parent() != obj.Pkg().Scope() {
		return nil
	}

	return []string{obj.Name()}
}

// takenOfSelection are the contract's names for sel, a method or a field
// reached through a value: the type it takes (typeTaken), and a method after
// it; a field counts with its type, as the methods of an interface do. Nothing
// for a type outside the package at path.
func takenOfSelection(sel *types.Selection, path string) []string {
	named := typeTaken(sel, path)
	if named == nil {
		return nil
	}
	typeName := named.Obj().Name()
	_, isInterface := named.Underlying().(*types.Interface)
	if sel.Kind() == types.FieldVal || isInterface {
		return []string{typeName}
	}

	return []string{typeName, typeName + "." + sel.Obj().Name()}
}

// typeTaken is the named type of the package at path that sel takes: for a
// field, the type the language holds the value as, else the first of the
// package the embedding leads through, since a field is part of a value's
// shape; for a method, the type that declares it, through the embedding, since
// a method is a declaration of its own. Nil where no type is the package's.
func typeTaken(sel *types.Selection, path string) *types.Named {
	t := sel.Recv()
	field := sel.Kind() == types.FieldVal
	if named := namedIn(t, path); field && named != nil {
		return named
	}
	for _, index := range sel.Index()[:len(sel.Index())-1] {
		s, ok := structOf(t)
		if !ok {
			return nil
		}
		t = s.Field(index).Type()
		if named := namedIn(t, path); field && named != nil {
			return named
		}
	}
	if method, isMethod := sel.Obj().(*types.Func); isMethod {
		if recv := method.Signature().Recv(); recv != nil {
			t = recv.Type()
		}
	}

	return namedIn(t, path)
}

// structOf is the struct t is, or points to.
func structOf(t types.Type) (*types.Struct, bool) {
	if p, isPointer := t.Underlying().(*types.Pointer); isPointer {
		t = p.Elem()
	}
	s, ok := t.Underlying().(*types.Struct)

	return s, ok
}

// namedIn is the named type t is, or points to, when it is of the package at
// path; nil otherwise.
func namedIn(t types.Type, path string) *types.Named {
	named := namedOf(t)
	if named == nil || named.Obj().Pkg() == nil || named.Obj().Pkg().Path() != path {
		return nil
	}

	return named
}

// namedOf is the named type t is, or points to.
func namedOf(t types.Type) *types.Named {
	if p, isPointer := t.(*types.Pointer); isPointer {
		t = p.Elem()
	}
	named, _ := t.(*types.Named)

	return named
}
