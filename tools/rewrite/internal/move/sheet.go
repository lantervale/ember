package move

import (
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"go/types"
	"maps"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"unicode/utf8"
)

// sheet is one Go file being rewritten.
type sheet struct {
	*run
	text
	all  map[string]*listed
	pkg  *checked
	file *ast.File
}

// reference is a use of a moved name through its import: ui.Div.
type reference struct {
	at  *ast.SelectorExpr
	pkg *types.PkgName
	to  symbol
}

func (s *sheet) rewrite() error {
	refs := s.references()
	calls := s.calls()
	specs := s.specs()
	kept := s.kept(specs, refs)
	changed, err := s.relocate(kept)
	if err != nil {
		return err
	}
	names, added, err := s.names(refs, calls, kept)
	if err != nil {
		return err
	}
	for _, ref := range refs {
		s.replace(ref.at, names[ref.to.path]+"."+ref.to.name)
	}
	for _, c := range calls {
		s.turn(c, names[c.to.path])
	}
	if len(specs) == 0 && len(added) > 0 {
		s.importFirst(added, names)
	} else {
		s.reimport(specs, kept, added, names)
	}
	s.listByHand()
	changed += len(refs) + len(calls) + s.onArgument() + s.onBeside() + s.respell() + s.rename()
	if changed == 0 {
		return nil
	}

	source, err := s.apply()
	if err != nil {
		return err
	}
	name := s.tokens.Name()
	s.written[name] = source
	s.tooLong(s.source, source)
	change := Change{File: s.local(name), References: changed}
	s.report.Changed = append(s.report.Changed, change)

	return nil
}

// references are the uses the rules can rewrite; the others are left, with
// the reason.
func (s *sheet) references() []reference {
	var refs []reference
	qualified := map[*ast.Ident]bool{}
	ast.Inspect(s.file, func(n ast.Node) bool {
		if sel, ok := n.(*ast.SelectorExpr); ok && s.packageOf(sel.X) != nil {
			qualified[sel.Sel] = true
			if to, moves := s.moved(sel.Sel); moves {
				refs = append(refs, reference{at: sel, pkg: s.packageOf(sel.X), to: to})
			}

			return false
		}
		id, ok := n.(*ast.Ident)
		if !ok || qualified[id] {
			return true
		}
		if to, moves := s.moved(id); moves {
			s.leaveBare(id, to)
		}

		return true
	})

	return refs
}

// packageOf is the import e names, nil for any other expression.
func (s *sheet) packageOf(e ast.Expr) *types.PkgName {
	id, ok := e.(*ast.Ident)
	if !ok {
		return nil
	}
	pkg, _ := s.pkg.info.Uses[id].(*types.PkgName)

	return pkg
}

// moved is where the name id uses goes, false when it stays: no rule moves
// it, this is its new home, or the file cannot import that home, which is
// reported.
func (s *sheet) moved(id *ast.Ident) (symbol, bool) {
	obj := s.pkg.info.Uses[id]
	if obj == nil || obj.Pkg() == nil || obj.Parent() != obj.Pkg().Scope() {
		return symbol{}, false
	}
	to, ok := s.moves.symbols[symbol{obj.Pkg().Path(), obj.Name()}]
	if !ok {
		return symbol{}, false
	}

	return to, s.canImport(id, to)
}

// canImport reports whether the file can import where to is, for its use
// id, and lists that use when it cannot. The new home itself keeps using
// the old name: there it is what the new one is made of.
func (s *sheet) canImport(id *ast.Ident, to symbol) bool {
	if to.path == s.pkg.path() {
		return false
	}
	if s.under(to.path) {
		why := fmt.Sprintf("%[1]s imports this package, so it cannot import %[1]s", short(to.path))
		s.leaveAt(id, why)
		return false
	}

	return true
}

// under reports a package the one at path imports, itself or through
// others. A test's own package is under none.
func (s *sheet) under(path string) bool {
	home := s.all[path]

	return home != nil && !s.pkg.external() && slices.Contains(home.Deps, s.pkg.path())
}

// leaveBare reports a use without its package's name before it.
func (s *sheet) leaveBare(id *ast.Ident, to symbol) {
	from := s.pkg.info.Uses[id].Pkg()
	if from.Path() == s.pkg.path() {
		s.leaveAt(id, "used inside its own package, which would have to import "+short(to.path))
		return
	}
	s.leaveAt(id, from.Name()+" is imported with a dot")
}

// leaveAt reports the use id. A package goes on using its own names until
// they are gone from it, so there it is expected.
func (s *sheet) leaveAt(id *ast.Ident, why string) {
	left := s.at(id.Pos())
	left.Name = id.Name
	left.Why = why
	left.Expected = s.pkg.info.Uses[id].Pkg().Path() == s.pkg.path() || s.moves.left[s.pkg.path()]
	s.report.Left = append(s.report.Left, left)
}

// lineLimit is the longest line the linter takes, in all three modules.
const lineLimit = 120

// tooLong lists the lines the rewriting made longer than the linter takes:
// where to wrap one is a person's to say. A line is known by how far it is
// from the end, as what comes in is imports, at the top.
func (s *sheet) tooLong(before, after []byte) {
	was := strings.Split(string(before), "\n")
	lines := strings.Split(string(after), "\n")
	for i, line := range lines {
		size := utf8.RuneCountInString(line)
		if size <= lineLimit {
			continue
		}
		if old := len(was) - len(lines) + i; old >= 0 && utf8.RuneCountInString(was[old]) > lineLimit {
			continue
		}
		left := Left{
			File:   s.local(s.tokens.Name()),
			Line:   i + 1,
			Column: lineLimit + 1,
			Name:   "the line",
			Why:    fmt.Sprintf("%d characters now, over %d: to wrap", size, lineLimit),
		}
		s.report.Left = append(s.report.Left, left)
	}
}

// at is the place of pos in the module.
func (s *sheet) at(pos token.Pos) Left {
	at := s.tokens.Position(pos)

	return Left{File: s.local(at.Filename), Line: at.Line, Column: at.Column}
}

// spec is an import of the file.
type spec struct {
	*ast.ImportSpec
	in   *ast.GenDecl
	path string
	pkg  *types.PkgName
	// text is what the import becomes when its folder moves.
	text string
}

func (s *sheet) specs() []spec {
	var specs []spec
	for _, decl := range s.file.Decls {
		in, ok := decl.(*ast.GenDecl)
		if !ok || in.Tok != token.IMPORT {
			continue
		}
		for _, d := range in.Specs {
			i, isImport := d.(*ast.ImportSpec)
			if !isImport {
				continue
			}
			path, err := strconv.Unquote(i.Path.Value)
			if err != nil || path == "C" {
				continue
			}
			pkg, _ := s.pkg.info.Implicits[i].(*types.PkgName)
			if i.Name != nil {
				pkg, _ = s.pkg.info.Defs[i.Name].(*types.PkgName)
			}
			specs = append(specs, spec{ImportSpec: i, in: in, path: path, pkg: pkg})
		}
	}

	return specs
}

// kept are the imports still used once refs have moved.
func (s *sheet) kept(specs []spec, refs []reference) []spec {
	left := map[*types.PkgName]int{}
	for _, obj := range s.pkg.info.Uses {
		if pkg, ok := obj.(*types.PkgName); ok {
			left[pkg]++
		}
	}
	gone := map[*types.PkgName]bool{}
	for _, ref := range refs {
		left[ref.pkg]--
		gone[ref.pkg] = left[ref.pkg] == 0
	}

	return slices.DeleteFunc(slices.Clone(specs), func(i spec) bool { return gone[i.pkg] })
}

// names is what the file calls each package refs go to, and those of them
// it has to import: one already imported keeps the name it has.
func (s *sheet) names(refs []reference, calls []call, kept []spec) (map[string]string, []string, error) {
	uses := map[string][]token.Pos{}
	for _, c := range calls {
		uses[c.to.path] = append(uses[c.to.path], c.at.Pos())
	}
	for _, ref := range refs {
		uses[ref.to.path] = append(uses[ref.to.path], ref.at.Pos())
	}
	names := map[string]string{}
	var added []string
	for _, path := range slices.Sorted(maps.Keys(uses)) {
		if name, ok := s.imported(path, uses[path], kept); ok {
			names[path] = name
			continue
		}
		name := packageName(path)
		if s.taken(name, uses[path], kept) {
			name = "ember" + name
		}
		if s.taken(name, uses[path], kept) {
			return nil, nil, fmt.Errorf("no free name for %s", path)
		}
		names[path] = name
		added = append(added, path)
	}

	return names, added, nil
}

// imported is what the file already calls the package at path everywhere
// in at.
func (s *sheet) imported(path string, at []token.Pos, kept []spec) (string, bool) {
	for _, i := range kept {
		if i.path != path || i.pkg == nil || i.pkg.Name() == "_" || i.pkg.Name() == "." {
			continue
		}
		hidden := func(pos token.Pos) bool { return s.seen(i.pkg.Name(), pos) != i.pkg }
		if !slices.ContainsFunc(at, hidden) {
			return i.pkg.Name(), true
		}
	}

	return "", false
}

// taken reports a name the file cannot give an import: the package or
// another import has it, or something nearer has it where the import
// would be used.
func (s *sheet) taken(name string, at []token.Pos, kept []spec) bool {
	if s.declares(filepath.Dir(s.tokens.Name()), s.file.Name.Name, name) {
		return true
	}
	if slices.ContainsFunc(kept, func(i spec) bool { return i.pkg != nil && i.pkg.Name() == name }) {
		return true
	}

	return slices.ContainsFunc(at, func(pos token.Pos) bool {
		obj := s.seen(name, pos)
		_, isImport := obj.(*types.PkgName)

		return obj != nil && !isImport
	})
}

// declares reports whether the package called pkg in dir declares name, in
// any of its files: one that another build has must not clash either.
func (r *run) declares(dir, pkg, name string) bool {
	key := [2]string{dir, pkg}
	if names, known := r.declared[key]; known {
		return names[name]
	}
	names := map[string]bool{}
	r.declared[key] = names
	files, _ := filepath.Glob(filepath.Join(dir, "*.go")) // the pattern is well made
	for _, path := range files {
		file, err := parser.ParseFile(token.NewFileSet(), path, nil, parser.SkipObjectResolution)
		if err != nil || file.Name.Name != pkg {
			continue
		}
		for _, decl := range file.Decls {
			for _, id := range declaredBy(decl) {
				names[id.Name] = true
			}
		}
	}

	return names[name]
}

// declaredBy are the names decl gives the package.
func declaredBy(decl ast.Decl) []*ast.Ident {
	if f, ok := decl.(*ast.FuncDecl); ok {
		if f.Recv != nil {
			return nil
		}

		return []*ast.Ident{f.Name}
	}
	group, ok := decl.(*ast.GenDecl)
	if !ok {
		return nil
	}
	var names []*ast.Ident
	for _, d := range group.Specs {
		switch d := d.(type) {
		case *ast.TypeSpec:
			names = append(names, d.Name)
		case *ast.ValueSpec:
			names = append(names, d.Names...)
		}
	}

	return names
}

// seen is what name means at pos.
func (s *sheet) seen(name string, pos token.Pos) types.Object {
	scope := s.pkg.info.Scopes[s.file].Innermost(pos)
	if scope == nil {
		return nil
	}
	_, obj := scope.LookupParent(name, pos)

	return obj
}
