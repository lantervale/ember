package cut

import (
	"go/ast"
	"go/parser"
	"go/token"
	"io/fs"
	"path"
	"path/filepath"
	"strconv"
	"strings"
)

// Users are the packages that name each exported name of the package at
// importPath, by that name: those of the module in dir, called as their
// folder there behind prefix. Tests are left out.
func Users(dir, prefix, importPath string) (map[string][]string, error) {
	users := map[string][]string{}
	err := filepath.WalkDir(dir, func(at string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			if at != dir && skipped(d.Name()) {
				return filepath.SkipDir
			}
			return nil
		}
		if !strings.HasSuffix(at, ".go") || strings.HasSuffix(at, "_test.go") {
			return nil
		}

		names, err := namesFrom(at, importPath)
		if err != nil {
			return err
		}
		folder, err := filepath.Rel(dir, filepath.Dir(at))
		if err != nil {
			return err
		}
		user := path.Join(prefix, filepath.ToSlash(folder))
		for _, name := range names {
			users[name] = insert(users[name], user)
		}
		return nil
	})

	return users, err
}

func skipped(folder string) bool {
	return strings.HasPrefix(folder, ".") || folder == "testdata" || folder == "node_modules"
}

// namesFrom are the names the file at takes from the package at importPath.
func namesFrom(at, importPath string) ([]string, error) {
	f, err := parser.ParseFile(token.NewFileSet(), at, nil, parser.SkipObjectResolution)
	if err != nil {
		return nil, err
	}
	called := importedAs(f, importPath)
	if called == "" {
		return nil, nil
	}

	var names []string
	ast.Inspect(f, func(n ast.Node) bool {
		s, ok := n.(*ast.SelectorExpr)
		if !ok {
			return true
		}
		if id, named := s.X.(*ast.Ident); named && id.Name == called {
			names = append(names, s.Sel.Name)
		}
		return true
	})

	return names, nil
}

// importedAs is the name f has for the package at importPath, "" when it
// does not import it.
func importedAs(f *ast.File, importPath string) string {
	for _, imp := range f.Imports {
		imported, err := strconv.Unquote(imp.Path.Value)
		if err != nil || imported != importPath {
			continue
		}
		if imp.Name != nil {
			return imp.Name.Name
		}
		return path.Base(importPath)
	}

	return ""
}
