package move

import (
	"bytes"
	"fmt"
	"go/ast"
	"go/format"
	"go/token"
	"go/types"
	"maps"
	"slices"
	"strconv"
	"strings"
)

// sheet is one file being rewritten. Only the bytes that change are
// touched, so the file keeps the layout its author gave it.
type sheet struct {
	*run
	tokens *token.File
	all    map[string]*listed
	pkg    *checked
	file   *ast.File
	source []byte
	edits  []edit
}

// edit replaces the bytes from start to end.
type edit struct {
	start, end int
	text       string
}

// reference is a use of a moved name through its import: ui.Div.
type reference struct {
	at *ast.SelectorExpr
	to symbol
}

func (s *sheet) rewrite() error {
	refs := s.references()
	if len(refs) == 0 {
		return nil
	}
	specs := s.specs()
	kept := s.kept(specs, refs)
	names, added, err := s.names(refs, kept)
	if err != nil {
		return err
	}
	for _, ref := range refs {
		s.replace(ref.at, names[ref.to.path]+"."+ref.to.name)
	}
	s.reimport(specs, kept, added, names)

	text, err := s.apply()
	if err != nil {
		return err
	}
	name := s.tokens.Name()
	s.written[name] = text
	change := Change{File: s.local(name), References: len(refs)}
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
				refs = append(refs, reference{at: sel, to: to})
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
	to, ok := s.moves[symbol{obj.Pkg().Path(), obj.Name()}]
	if !ok || to.path == s.pkg.path() {
		return symbol{}, false
	}
	if s.under(to.path) {
		why := fmt.Sprintf("%[1]s imports this package, so it cannot import %[1]s", short(to.path))
		s.leave(s.tokens.Position(id.Pos()), id.Name, why)
		return symbol{}, false
	}

	return to, true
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
	why := from.Name() + " is imported with a dot"
	if from.Path() == s.pkg.path() {
		why = "used inside its own package, which would have to import " + short(to.path)
	}
	s.leave(s.tokens.Position(id.Pos()), id.Name, why)
}

// spec is an import of the file.
type spec struct {
	*ast.ImportSpec
	in   *ast.GenDecl
	path string
	pkg  *types.PkgName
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
		pkg := s.packageOf(ref.at.X)
		left[pkg]--
		gone[pkg] = left[pkg] == 0
	}

	return slices.DeleteFunc(slices.Clone(specs), func(i spec) bool { return gone[i.pkg] })
}

// names is what the file calls each package refs go to, and those of them
// it has to import: one already imported keeps the name it has.
func (s *sheet) names(refs []reference, kept []spec) (map[string]string, []string, error) {
	uses := map[string][]token.Pos{}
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
	if s.pkg.types.Scope().Lookup(name) != nil {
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

// seen is what name means at pos.
func (s *sheet) seen(name string, pos token.Pos) types.Object {
	scope := s.pkg.info.Scopes[s.file].Innermost(pos)
	if scope == nil {
		return nil
	}
	_, obj := scope.LookupParent(name, pos)

	return obj
}

func (s *sheet) replace(n ast.Node, text string) {
	e := edit{
		start: s.tokens.Offset(n.Pos()),
		end:   s.tokens.Offset(n.End()),
		text:  text,
	}
	s.edits = append(s.edits, e)
}

// apply gives the file with its edits made. A file gofmt had nothing to
// say about still has nothing said about it: names of another length move
// the comments they are lined up with.
func (s *sheet) apply() ([]byte, error) {
	slices.SortStableFunc(s.edits, func(a, b edit) int { return a.start - b.start })
	var out bytes.Buffer
	at := 0
	for _, e := range s.edits {
		out.Write(s.source[at:e.start])
		out.WriteString(e.text)
		at = e.end
	}
	out.Write(s.source[at:])

	formatted, err := format.Source(s.source)
	if err != nil || !bytes.Equal(formatted, s.source) {
		return out.Bytes(), nil //nolint:nilerr // the source type-checked: it is only laid out its own way
	}

	return format.Source(out.Bytes())
}

// alike is how many folders two import paths start with in common.
func alike(a, b string) int {
	as, bs := strings.Split(a, "/"), strings.Split(b, "/")
	n := 0
	for n < len(as) && n < len(bs) && as[n] == bs[n] {
		n++
	}

	return n
}
