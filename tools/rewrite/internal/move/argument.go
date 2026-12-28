package move

import (
	"go/ast"
	"go/types"
	"strings"
)

// onArgument rewrites the calls of the methods that are now called on what they were
// given, parent.Remove(child) to child.Remove(), and gives how many it did. A call without
// an argument is one of the new method already.
func (s *sheet) onArgument() int {
	turned := 0
	called := map[*ast.SelectorExpr]bool{}
	ast.Inspect(s.file, func(n ast.Node) bool {
		if call, ok := n.(*ast.CallExpr); ok {
			sel, isMethod := ast.Unparen(call.Fun).(*ast.SelectorExpr)
			if isMethod && s.goesToArgument(sel) {
				called[sel] = true
				if len(call.Args) == 1 {
					s.callOnArgument(call, sel.Sel.Name)
					turned++
				}
			}
		}
		if sel, ok := n.(*ast.SelectorExpr); ok && !called[sel] && s.goesToArgument(sel) {
			s.leaveAt(sel.Sel, "a method used as a value")
		}

		return true
	})

	return turned
}

func (s *sheet) goesToArgument(sel *ast.SelectorExpr) bool {
	method, ok := s.methodOf(sel)

	return ok && s.moves.onArgument[method]
}

// callOnArgument leaves the argument of call where it stands, so that what is in it may be
// rewritten too, and puts the method after it.
func (s *sheet) callOnArgument(call *ast.CallExpr, method string) {
	argument := call.Args[0]
	before, after := "", "."+method+"()"
	if bindsLooser(argument) {
		before, after = "(", ")"+after
	}

	s.edits = append(s.edits, edit{
		start: s.offset(call.Pos()),
		end:   s.offset(argument.Pos()),
		text:  before,
	})
	s.edits = append(s.edits, edit{
		start: s.offset(argument.End()),
		end:   s.offset(call.End()),
		text:  after,
	})
}

// bindsLooser reports an expression that a method after it would be taken into.
func bindsLooser(e ast.Expr) bool {
	switch e.(type) {
	case *ast.StarExpr, *ast.UnaryExpr, *ast.BinaryExpr:
		return true
	}

	return false
}

// methodOf is the method sel names, on the type that declares it.
func (s *sheet) methodOf(sel *ast.SelectorExpr) (symbol, bool) {
	f, ok := s.pkg.info.Uses[sel.Sel].(*types.Func)
	if !ok {
		return symbol{}, false
	}
	receiver := f.Signature().Recv()
	if receiver == nil {
		return symbol{}, false
	}
	named, ok := types.Unalias(elem(receiver.Type())).(*types.Named)
	if !ok || named.Obj().Pkg() == nil {
		return symbol{}, false
	}

	return symbol{named.Obj().Pkg().Path(), named.Obj().Name() + "." + f.Name()}, true
}

// declaring is the method from, on the type that declares it: ui may only give its name to
// a type another package has.
func declaring(check *checker, from symbol) (symbol, bool) {
	name, method, isMethod := strings.Cut(from.name, ".")
	if !isMethod || check.all[from.path] == nil {
		return symbol{}, false
	}
	pkg, err := check.surface(from.path)
	if err != nil {
		return symbol{}, false
	}
	obj := pkg.Scope().Lookup(name)
	if obj == nil {
		return symbol{}, false
	}
	named, ok := types.Unalias(obj.Type()).(*types.Named)
	if !ok {
		return symbol{}, false
	}

	return symbol{named.Obj().Pkg().Path(), named.Obj().Name() + "." + method}, true
}
