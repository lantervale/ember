package cut

import (
	"go/ast"
	"go/constant"
	"go/types"
	"slices"
)

// rowType is the type a longhand's entry in the property table has, and
// ByHand what builds one written out as a literal.
const (
	rowType = "prop"
	ByHand  = "by hand"
)

// Row is an entry of the property table: how a longhand is read and kept.
type Row struct {
	// Property is the longhand, or the expression that names several.
	Property string
	// Builder is the function that makes the entry, or ByHand.
	Builder string
	// Files are the files of the readers it names, or the file it is
	// written in when it names none.
	Files []string
	// Flagged is whether it writes a flag beside a value.
	Flagged bool
}

// rows are the entries of the property table, wherever they are written.
func (r *reader) rows() []Row {
	var rows []Row
	for i := range r.sources {
		s := &r.sources[i]
		if r.builds(s.node) {
			continue
		}
		rows = append(rows, r.rowsIn(s)...)
	}

	return rows
}

// builds reports whether n is a function that makes an entry out of what
// it is given: its body is no entry itself.
func (r *reader) builds(n ast.Node) bool {
	f, ok := n.(*ast.FuncDecl)
	if !ok || f.Type.Results == nil {
		return false
	}
	given := f.Recv.NumFields() + f.Type.Params.NumFields()

	return given > 0 && r.isRow(f.Type.Results.List[0].Type)
}

func (r *reader) isRow(e ast.Expr) bool {
	named, ok := r.info.TypeOf(e).(*types.Named)

	return ok && named.Obj().Name() == rowType && named.Obj().Pkg() == r.pkg
}

func (r *reader) rowsIn(s *source) []Row {
	var rows []Row
	property := s.decl.Name
	ast.Inspect(s.node, func(n ast.Node) bool {
		switch n := n.(type) {
		case *ast.KeyValueExpr:
			if r.isRow(n.Value) {
				property = r.text(n.Key)
			}
		case *ast.AssignStmt:
			if at, ok := n.Lhs[0].(*ast.IndexExpr); ok && r.isRow(n.Rhs[0]) {
				property = r.text(at.Index)
			}
		case ast.Expr:
			if !r.makesRow(n) {
				return true
			}
			if builder := r.builder(n); builder != "" {
				rows = append(rows, r.row(s, property, builder, n))
			}
			return false
		}
		return true
	})

	return rows
}

// makesRow reports whether e makes an entry, by a call or a literal.
func (r *reader) makesRow(e ast.Expr) bool {
	switch e.(type) {
	case *ast.CallExpr, *ast.CompositeLit:
		return r.isRow(e)
	}

	return false
}

// text is what e says, or how it is written when that is worked out.
func (r *reader) text(e ast.Expr) string {
	if v := r.info.Types[e].Value; v != nil && v.Kind() == constant.String {
		return constant.StringVal(v)
	}

	return types.ExprString(e)
}

// builder is what makes e, behind the functions that only change an entry
// they are given. It is "" for a function given nothing, whose body is the
// entry.
func (r *reader) builder(e ast.Expr) string {
	call, ok := e.(*ast.CallExpr)
	if !ok {
		return ByHand
	}

	if method, called := call.Fun.(*ast.SelectorExpr); called && r.isRow(method.X) {
		return r.builder(method.X)
	}
	for _, arg := range call.Args {
		if r.isRow(arg) {
			return r.builder(arg)
		}
	}
	if len(call.Args) == 0 {
		return ""
	}

	return types.ExprString(call.Fun)
}

func (r *reader) row(s *source, property, builder string, e ast.Expr) Row {
	row := Row{
		Property: property,
		Builder:  builder,
		Files:    r.readers(e),
		Flagged:  r.flagged(e),
	}
	if len(row.Files) == 0 {
		row.Files = []string{s.decl.File}
	}

	return row
}

// readers are the files of the functions e names that take a value: a list
// of tokens.
func (r *reader) readers(e ast.Expr) []string {
	var files []string
	ast.Inspect(e, func(n ast.Node) bool {
		id, ok := n.(*ast.Ident)
		if !ok {
			return true
		}
		f, ok := r.info.Uses[id].(*types.Func)
		if !ok {
			return true
		}
		d := r.of[f.Origin()]
		if d != nil && r.takesValue(f) && !slices.Contains(files, d.File) {
			files = append(files, d.File)
		}
		return true
	})
	slices.Sort(files)

	return files
}

func (r *reader) takesValue(f *types.Func) bool {
	for given := range f.Signature().Params().Variables() {
		list, ok := given.Type().(*types.Slice)
		if !ok {
			continue
		}
		if of, named := list.Elem().(*types.Named); named && slices.Contains(r.marks.Tokens, of.Obj().Name()) {
			return true
		}
	}

	return false
}

// flagged reports whether a function of e that takes tokens assigns
// several things, one of them a flag.
func (r *reader) flagged(e ast.Expr) bool {
	found := false
	ast.Inspect(e, func(n ast.Node) bool {
		if f, ok := n.(*ast.FuncLit); ok && names(f.Type, r.marks.Tokens) {
			found = found || r.setsFlag(f.Body)
			return false
		}
		return true
	})

	return found
}

func (r *reader) setsFlag(body *ast.BlockStmt) bool {
	kept := map[string]bool{}
	flag := false
	ast.Inspect(body, func(n ast.Node) bool {
		set, ok := n.(*ast.AssignStmt)
		if !ok {
			return true
		}
		for _, to := range set.Lhs {
			if _, local := to.(*ast.Ident); local {
				continue
			}
			kept[types.ExprString(to)] = true
			basic, isBasic := r.info.TypeOf(to).Underlying().(*types.Basic)
			flag = flag || isBasic && basic.Info()&types.IsBoolean != 0
		}
		return true
	})

	return flag && len(kept) > 1
}
