package move

import (
	"fmt"
	"go/ast"
	"go/token"
	"go/types"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
)

// forwarders are the declarations of file that only pass on a name of the
// package at from, under that same name: an alias, a constant or a variable
// that is it, a function that calls it with its own arguments.
func forwarders(file *ast.File, from string) []ast.Node {
	at := slices.IndexFunc(file.Imports, func(i *ast.ImportSpec) bool { return pathOf(i) == from })
	if at < 0 {
		return nil
	}
	pkg := calledIn(file.Imports[at])

	var found []ast.Node
	for _, decl := range file.Decls {
		switch decl := decl.(type) {
		case *ast.FuncDecl:
			if passesOn(decl, pkg) {
				found = append(found, decl)
			}
		case *ast.GenDecl:
			found = append(found, forwardersOf(decl, pkg)...)
		}
	}

	return found
}

// forwardersOf are those of a group: the whole of it when it has nothing
// else.
func forwardersOf(decl *ast.GenDecl, pkg string) []ast.Node {
	var found []ast.Node
	for _, d := range decl.Specs {
		switch d := d.(type) {
		case *ast.TypeSpec:
			if d.Assign.IsValid() && d.TypeParams == nil && names(d.Type, pkg, d.Name.Name) {
				found = append(found, d)
			}
		case *ast.ValueSpec:
			if len(d.Values) == 0 && decl.Tok == token.CONST {
				return nil // it repeats the one before it
			}
			if len(d.Values) == len(d.Names) && eachNames(d, pkg) {
				found = append(found, d)
			}
		}
	}
	if len(found) > 0 && len(found) == len(decl.Specs) {
		return []ast.Node{decl}
	}

	return found
}

func eachNames(d *ast.ValueSpec, pkg string) bool {
	for i, value := range d.Values {
		if !names(value, pkg, d.Names[i].Name) {
			return false
		}
	}

	return true
}

// names reports that e is the name of the package called pkg.
func names(e ast.Expr, pkg, name string) bool {
	sel, ok := e.(*ast.SelectorExpr)
	if !ok || sel.Sel.Name != name {
		return false
	}
	id, ok := sel.X.(*ast.Ident)

	return ok && id.Name == pkg
}

// passesOn reports a function that is one call of pkg's of the same name,
// with its own arguments in their order.
func passesOn(f *ast.FuncDecl, pkg string) bool {
	if f.Recv != nil || f.Type.TypeParams != nil || f.Body == nil || len(f.Body.List) != 1 {
		return false
	}
	call := onlyCall(f.Body.List[0])
	if call == nil || !names(call.Fun, pkg, f.Name.Name) {
		return false
	}
	var parameters []string
	variadic := false
	for _, field := range f.Type.Params.List {
		_, variadic = field.Type.(*ast.Ellipsis)
		for _, name := range field.Names {
			parameters = append(parameters, name.Name)
		}
	}
	if len(call.Args) != len(parameters) || call.Ellipsis.IsValid() != variadic {
		return false
	}
	for i, arg := range call.Args {
		id, ok := arg.(*ast.Ident)
		if !ok || id.Name != parameters[i] {
			return false
		}
	}

	return true
}

// onlyCall is the call statement makes, or returns alone.
func onlyCall(statement ast.Stmt) *ast.CallExpr {
	var made ast.Expr
	switch statement := statement.(type) {
	case *ast.ExprStmt:
		made = statement.X
	case *ast.ReturnStmt:
		if len(statement.Results) == 1 {
			made = statement.Results[0]
		}
	}
	call, _ := made.(*ast.CallExpr)

	return call
}

// folding is a file rewritten for a merge.
type folding struct {
	*sheet
	rule  Rule
	specs []spec
	// gone are the declarations that go: the file's own names for what comes.
	gone []ast.Node
}

// merge rewrites the file for rule, which merges a folder in a package: one
// import is left of the two, and in that package none.
func (s *sheet) merge(rule Rule) error {
	f := folding{sheet: s, rule: rule, specs: s.specs()}
	changed := 0
	if f.stays() && !s.mergedAlready(rule) {
		f.gone = forwarders(s.file, rule.From)
		changed += f.cut() + f.makeRoom()
	}
	if f.moves() {
		changed += f.climb() + s.rename()
	}
	f.unreachable()

	imported, err := f.join()
	if err != nil {
		return err
	}
	changed += imported
	if changed == 0 {
		return nil
	}

	return f.written(changed)
}

// stays reports a file of the destination, its external tests' left out.
func (f *folding) stays() bool { return f.pkg.path() == f.rule.To && !f.pkg.external() }

// moves reports a file of the folder that moves, its external tests' too.
func (f *folding) moves() bool {
	path := f.pkg.path()
	if f.pkg.external() {
		path = f.pkg.ForTest
	}
	_, moves := f.run.moves.folder(path)

	return moves
}

// inside reports a file of what becomes the one package.
func (f *folding) inside() bool {
	return !f.pkg.external() && (f.pkg.path() == f.rule.To || f.pkg.path() == f.rule.From)
}

// written keeps the file as the edits make it, or as gone when it only
// passed on what comes.
func (f *folding) written(changed int) error {
	name := f.tokens.Name()
	f.report.Changed = append(f.report.Changed, Change{File: f.local(name), References: changed})
	if f.empty() {
		f.removed[name] = true
		return nil
	}
	source, err := f.apply()
	if err != nil {
		return err
	}
	f.run.written[name] = source
	f.tooLong(f.source, source)

	return nil
}

// empty reports a file that has lost all it declared.
func (f *folding) empty() bool {
	if len(f.gone) == 0 || f.file.Doc != nil {
		return false
	}

	return !slices.ContainsFunc(f.file.Decls, func(decl ast.Decl) bool {
		in, ok := decl.(*ast.GenDecl)
		imports := ok && in.Tok == token.IMPORT

		return !imports && !within(f.gone, decl.Pos())
	})
}

// cut takes the declarations that go off the file, their comments too.
func (f *folding) cut() int {
	for _, n := range f.gone {
		doc, after := commentsOf(n)
		start, end := n.Pos(), n.End()
		if doc != nil {
			start = doc.Pos()
		}
		if after != nil {
			end = after.End()
		}
		f.cutLines(span{start, end})
	}

	return len(f.gone)
}

// span is a stretch of a file.
type span struct{ from, to token.Pos }

func (s span) Pos() token.Pos { return s.from }
func (s span) End() token.Pos { return s.to }

// commentsOf are the comments before and beside the declaration n.
func commentsOf(n ast.Node) (*ast.CommentGroup, *ast.CommentGroup) {
	switch n := n.(type) {
	case *ast.FuncDecl:
		return n.Doc, nil
	case *ast.GenDecl:
		return n.Doc, nil
	case *ast.TypeSpec:
		return n.Doc, n.Comment
	case *ast.ValueSpec:
		return n.Doc, n.Comment
	}

	return nil, nil
}

// makeRoom gives the destination's names the rule was told of their new
// ones, in its comments too.
func (f *folding) makeRoom() int {
	changed := 0
	rename := func(start int, old, name string) {
		f.edits = append(f.edits, edit{start: start, end: start + len(old), text: name})
		changed++
	}
	ast.Inspect(f.file, func(n ast.Node) bool {
		id, ok := n.(*ast.Ident)
		if !ok {
			return true
		}
		name, told := f.rule.Merge.Names[id.Name]
		if told && f.ownName(id) {
			rename(f.offset(id.Pos()), id.Name, name)
		}

		return true
	})
	for _, group := range f.file.Comments {
		if within(f.gone, group.Pos()) {
			continue
		}
		start := f.offset(group.Pos())
		text := f.source[start:f.offset(group.End())]
		for old, name := range f.rule.Merge.Names {
			for from := 0; ; {
				at := indexOf(text[from:], old)
				if at < 0 {
					break
				}
				rename(start+from+at, old, name)
				from += at + len(old)
			}
		}
	}

	return changed
}

// ownName reports an identifier that is a name of the file's own package,
// not of something in it.
func (f *folding) ownName(id *ast.Ident) bool {
	obj := f.pkg.info.Uses[id]
	if obj == nil {
		obj = f.pkg.info.Defs[id]
	}

	return obj != nil && obj.Pkg() == f.pkg.types && obj.Parent() == f.pkg.types.Scope()
}

// join leaves the file one import of the merged package and makes it the
// name before each use, or none in the package itself.
func (f *folding) join() (int, error) {
	if !slices.ContainsFunc(f.specs, f.comes) {
		return 0, nil
	}
	uses := f.qualified()
	kept := slices.DeleteFunc(slices.Clone(f.specs), func(i spec) bool { return f.ours(i) || f.unused(i) })
	changed := f.follow(kept)
	if f.inside() {
		if err := f.bare(uses); err != nil {
			return 0, err
		}
		f.reimport(f.specs, kept, nil, nil)

		return changed + len(uses) + 1, nil
	}

	name, err := f.free(uses, kept)
	if err != nil {
		return 0, err
	}
	for _, sel := range uses {
		f.replace(sel.X, name)
	}
	kept = append(kept, f.one(name)...)
	f.reimport(f.specs, kept, nil, nil)

	return changed + len(uses) + 1, nil
}

// comes reports an import of the package that moves, or of one under it.
func (f *folding) comes(i spec) bool {
	_, moves := f.run.moves.folder(i.path)

	return moves
}

// ours reports an import of either package.
func (f *folding) ours(i spec) bool { return i.path == f.rule.From || i.path == f.rule.To }

// unused reports an import only what goes used.
func (f *folding) unused(i spec) bool {
	used, left := false, false
	for id, obj := range f.pkg.info.Uses {
		if obj != i.pkg || i.pkg == nil || id.Pos() < f.file.Pos() || id.Pos() >= f.file.End() {
			continue
		}
		used = true
		left = left || !within(f.gone, id.Pos())
	}

	return used && !left
}

// follow gives the imports of what is under the folder their new path.
func (f *folding) follow(kept []spec) int {
	changed := 0
	for i := range kept {
		to, moves := f.run.moves.folder(kept[i].path)
		if !moves {
			continue
		}
		kept[i].path = to
		kept[i].text = strconv.Quote(to)
		if kept[i].Name != nil {
			kept[i].text = kept[i].Name.Name + " " + kept[i].text
		}
		changed++
	}

	return changed
}

// qualified are the uses of either package by its name, but in what goes.
func (f *folding) qualified() []*ast.SelectorExpr {
	var uses []*ast.SelectorExpr
	ast.Inspect(f.file, func(n ast.Node) bool {
		sel, ok := n.(*ast.SelectorExpr)
		if !ok {
			return true
		}
		pkg := f.packageOf(sel.X)
		if pkg == nil {
			return true
		}
		path := pkg.Imported().Path()
		if (path == f.rule.From || path == f.rule.To) && !within(f.gone, sel.Pos()) {
			uses = append(uses, sel)
		}

		return false
	})

	return uses
}

// bare takes the package's name off uses, in the package itself. One that
// something nearer would hide ends the run.
func (f *folding) bare(uses []*ast.SelectorExpr) error {
	for _, sel := range uses {
		obj := f.seen(sel.Sel.Name, sel.Pos())
		if obj != nil && obj.Parent() != f.pkg.types.Scope() && obj.Parent() != types.Universe {
			at := f.at(sel.Pos())

			return fmt.Errorf("%d:%d: %s would be the %s nearer to it", at.Line, at.Column, sel.Sel.Name, sel.Sel.Name)
		}
		f.edits = append(f.edits, edit{start: f.offset(sel.Pos()), end: f.offset(sel.Sel.Pos())})
	}

	return nil
}

// free is what the file can call the merged package at uses.
func (f *folding) free(uses []*ast.SelectorExpr, kept []spec) (string, error) {
	at := make([]token.Pos, 0, len(uses))
	for _, sel := range uses {
		at = append(at, sel.Pos())
	}
	name := packageName(f.rule.To)
	if !f.taken(name, at, kept) {
		return name, nil
	}
	name = "ember" + name
	if !f.taken(name, at, kept) {
		return name, nil
	}

	return "", fmt.Errorf("no free name for %s", f.rule.To)
}

// one is the import that stands for all those of the two packages: under
// name when one was used by its name, for its effect otherwise. An import
// with a dot stays one.
func (f *folding) one(name string) []spec {
	by := map[string]spec{}
	for _, i := range f.specs {
		if !f.ours(i) {
			continue
		}
		kind := calledIn(i.ImportSpec)
		if kind != "_" && kind != "." {
			kind = name
		}
		if known, has := by[kind]; has && known.path == f.rule.To {
			continue
		}
		i.text = strconv.Quote(f.rule.To)
		if kind != packageName(f.rule.To) {
			i.text = kind + " " + i.text
		}
		by[kind] = i
	}

	var kept []spec
	named, isNamed := by[name]
	dotted, isDotted := by["."]
	if isNamed {
		kept = append(kept, named)
	}
	if isDotted {
		kept = append(kept, dotted)
	}
	if len(kept) == 0 {
		kept = append(kept, by["_"])
	}

	return kept
}

// unreachable lists the imports the file cannot have after the move: Go
// keeps an internal package to its neighbours, and refuses a circle.
func (f *folding) unreachable() {
	for _, i := range f.specs {
		why := ""
		if above, _, internal := strings.Cut(i.path, "/internal/"); internal && f.moves() && f.outOf(above) {
			why = "only what is under " + short(above) + " may import it"
		}
		if i.path == f.rule.From && !f.inside() && f.under(f.rule.To) {
			why = short(f.rule.To) + " imports this package, so it cannot import " + short(f.rule.To)
		}
		if why == "" {
			continue
		}
		left := f.at(i.ImportSpec.Pos())
		left.Name = short(i.path)
		left.Why = why
		f.report.Left = append(f.report.Left, left)
	}
}

// outOf reports that the file's new place is not under the folder above.
func (f *folding) outOf(above string) bool {
	return f.rule.To != above && !strings.HasPrefix(f.rule.To, above+"/")
}

// climb shortens or lengthens the paths of the file that climb to the
// module's folder, "../../docs", to where the file goes. It lists those that
// lead to another place outside the folder.
func (f *folding) climb() int {
	from, inside := f.home(f.rule.From)
	if !inside {
		return 0
	}
	to, _ := f.home(f.rule.To)
	c := climbing{
		folding: f,
		dir:     filepath.Dir(f.tokens.Name()),
		old:     filepath.Join(f.dir, from),
		less:    strings.Count(from, "/") - strings.Count(to, "/"),
	}
	joined := map[ast.Expr]bool{}
	ast.Inspect(f.file, func(n ast.Node) bool {
		switch n := n.(type) {
		case *ast.CallExpr:
			for _, arg := range c.join(n) {
				joined[arg] = true
			}
		case *ast.BasicLit:
			if !joined[n] {
				c.literal(n)
			}
		}

		return true
	})

	return c.changed
}

// climbing follows the paths of a file in dir, under the folder old, that
// climb out of it.
type climbing struct {
	*folding
	dir, old string
	// less is how many folders fewer there are above the new place.
	less    int
	changed int
}

// literal is a path in one string.
func (c *climbing) literal(n *ast.BasicLit) {
	path := stringOf(n)
	if !strings.HasPrefix(path, "../") || !c.leaves(path) {
		return
	}
	if !c.toTheTop(path) || c.less < 0 {
		c.leavePath(n, path)
		return
	}
	at := c.offset(n.Pos()) + 1
	c.edits = append(c.edits, edit{start: at, end: at + c.less*len("../")})
	c.changed++
}

// join is a path given folder by folder, Join("..", "..", "docs"): the
// arguments it is made of, none for another call.
func (c *climbing) join(call *ast.CallExpr) []ast.Expr {
	sel, ok := call.Fun.(*ast.SelectorExpr)
	if !ok || sel.Sel.Name != "Join" || c.packageOf(sel.X) == nil {
		return nil
	}
	var parts []string
	for _, arg := range call.Args {
		n, isLiteral := arg.(*ast.BasicLit)
		if !isLiteral {
			break
		}
		parts = append(parts, stringOf(n))
	}
	ups := 0
	for ups < len(parts) && parts[ups] == ".." {
		ups++
	}
	path := strings.Join(parts, "/")
	if ups == 0 || !c.leaves(path) {
		return nil
	}
	args := call.Args[:len(parts)]
	if !c.toTheTop(path) || c.less < 0 || c.less >= len(call.Args) || c.less > ups {
		c.leavePath(call.Args[0], path)
		return args
	}
	if c.less > 0 {
		e := edit{start: c.offset(call.Args[0].Pos()), end: c.offset(call.Args[c.less].Pos())}
		c.edits = append(c.edits, e)
		c.changed++
	}

	return args
}

// leaves reports a path that leads to something out of the folder that
// moves.
func (c *climbing) leaves(path string) bool {
	target := filepath.Join(c.dir, filepath.FromSlash(path))
	under := target == c.old || strings.HasPrefix(target, c.old+string(filepath.Separator))

	return !under && exists(target)
}

// toTheTop reports a path that climbs to the module's folder first.
func (c *climbing) toTheTop(path string) bool {
	depth := strings.Count(c.local(c.dir), "/") + 1

	return strings.HasPrefix(path+"/", strings.Repeat("../", depth))
}

func (c *climbing) leavePath(n ast.Node, path string) {
	left := c.at(n.Pos())
	left.Name = path
	left.Why = "a path out of the folder that moves"
	c.report.Left = append(c.report.Left, left)
}

// stringOf is the string n writes, "" for another literal.
func stringOf(n *ast.BasicLit) string {
	if n.Kind != token.STRING {
		return ""
	}
	text, _ := strconv.Unquote(n.Value) // the parser took it

	return text
}
