package move

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"go/types"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
)

// listed is a package as go list describes it.
type listed struct {
	ImportPath string            `json:"ImportPath"`
	Dir        string            `json:"Dir"`
	GoFiles    []string          `json:"GoFiles"`
	CgoFiles   []string          `json:"CgoFiles"`
	ImportMap  map[string]string `json:"ImportMap"`
	Deps       []string          `json:"Deps"`
	ForTest    string            `json:"ForTest"`
	Module     *module           `json:"Module"`
	Error      *failure          `json:"Error"`
}

// module is the module a package is in, and failure why it cannot be
// loaded.
type (
	module struct {
		GoVersion string `json:"GoVersion"`
	}
	failure struct {
		Err string `json:"Err"`
	}
)

// path is the package's import path without the test it was built for.
func (p *listed) path() string {
	path, _, _ := strings.Cut(p.ImportPath, " ")

	return path
}

// there reports a package go list found.
func (p *listed) there() bool { return p != nil && (p.Error == nil || len(p.GoFiles) > 0) }

// external reports a test's own package, which nothing imports.
func (p *listed) external() bool { return p.ForTest != "" && p.path() == p.ForTest+"_test" }

// whole reports the package as all its files make it: with its tests, when
// it has some, and not built again for another package's.
func (p *listed) whole(all map[string]*listed) bool {
	if p.ForTest != "" {
		return p.path() == p.ForTest || p.external()
	}
	_, tested := all[p.ImportPath+" ["+p.ImportPath+".test]"]

	return !tested && !strings.HasSuffix(p.ImportPath, ".test")
}

// files are the package's Go files, whole paths.
func (p *listed) files() []string {
	files := slices.Concat(p.GoFiles, p.CgoFiles)
	for i, name := range files {
		if !filepath.IsAbs(name) {
			files[i] = filepath.Join(p.Dir, name)
		}
	}

	return files
}

// list describes patterns and all they import, from dir, as c builds them.
// It compiles nothing, so any system can be asked for.
func (c configuration) list(dir string, patterns ...string) (map[string]*listed, error) {
	args := []string{"list", "-e", "-deps", "-test", "-json", "-tags", strings.Join(c.tags, ",")}
	if c.alone != "" {
		patterns = []string{c.alone}
	}
	args = append(args, patterns...)
	cmd := exec.CommandContext(context.Background(), "go", args...)
	cmd.Dir = dir
	cmd.Env = append(
		os.Environ(),
		"GOOS="+c.system,
		"GOARCH="+c.arch,
		"CGO_ENABLED=1",
	)
	var complaint bytes.Buffer
	cmd.Stderr = &complaint
	out, err := cmd.Output()
	if err != nil {
		return nil, fmt.Errorf("go list: %w: %s", err, complaint.String())
	}

	all := map[string]*listed{}
	for decoder := json.NewDecoder(bytes.NewReader(out)); ; {
		p := &listed{}
		err = decoder.Decode(p)
		if errors.Is(err, io.EOF) {
			return all, nil
		}
		if err != nil {
			return nil, fmt.Errorf("go list: %w", err)
		}
		all[p.ImportPath] = p
	}
}

// checked is a package type-checked with the bodies of its functions.
type checked struct {
	*listed
	files []*ast.File
	types *types.Package
	info  *types.Info
}

// checker type-checks packages from their source, so nothing needs to be
// compiled first.
type checker struct {
	files *token.FileSet
	all   map[string]*listed
	sizes types.Sizes
	done  map[string]*types.Package
	moves moves
}

func (c configuration) checker(all map[string]*listed, moves moves) *checker {
	return &checker{
		files: token.NewFileSet(),
		all:   all,
		sizes: types.SizesFor("gc", c.arch),
		done:  map[string]*types.Package{"unsafe": types.Unsafe},
		moves: moves,
	}
}

// check type-checks p whole. An error counts in a file ours says is to be
// rewritten, when it could hide a reference from the rules. Others do not:
// a constant only a C compiler knows makes some.
func (c *checker) check(p *listed, ours func(file string) bool) (*checked, error) {
	syntax, err := c.parse(p, parser.ParseComments)
	if err != nil {
		return nil, err
	}
	c.nameTheLeft(syntax)
	info := &types.Info{
		Defs:      map[*ast.Ident]types.Object{},
		Uses:      map[*ast.Ident]types.Object{},
		Implicits: map[ast.Node]types.Object{},
		Scopes:    map[ast.Node]*types.Scope{},

		Selections: map[*ast.SelectorExpr]*types.Selection{},
	}
	found := map[string][]error{}
	conf := c.config(p)
	conf.Error = func(err error) {
		file := ""
		if at := (types.Error{}); errors.As(err, &at) {
			file = at.Fset.Position(at.Pos).Filename
		}
		found[file] = append(found[file], err)
	}
	pkg, _ := conf.Check(p.path(), c.files, syntax, info) // its error is the first conf.Error got
	wrong := found[""]
	for _, file := range syntax {
		name := c.files.Position(file.FileStart).Filename
		if ours(name) && c.hides(file, info) {
			wrong = append(wrong, found[name]...)
		}
	}
	if len(wrong) > 0 {
		return nil, fmt.Errorf("%s does not type-check: %w", p.path(), errors.Join(wrong...))
	}

	return &checked{listed: p, files: syntax, types: pkg, info: info}, nil
}

// hides reports a file where what does not type-check could be a reference:
// it imports a package the rules are about, or uses the name of a method
// they move on something of no known type.
func (c *checker) hides(file *ast.File, info *types.Info) bool {
	for _, i := range file.Imports {
		path, err := strconv.Unquote(i.Path.Value)
		if _, moves := c.moves.folder(path); err != nil || moves || c.moves.left[path] {
			return true
		}
	}
	hidden := false
	ast.Inspect(file, func(n ast.Node) bool {
		if sel, ok := n.(*ast.SelectorExpr); ok && info.Uses[sel.Sel] == nil && c.moves.method(sel.Sel.Name) {
			hidden = true
		}

		return !hidden
	})

	return hidden
}

// surface type-checks what the package id declares, for those that import
// it: not the bodies of its functions, and whatever is wrong in it is the
// importer's to find.
func (c *checker) surface(id string) (*types.Package, error) {
	if pkg := c.done[id]; pkg != nil {
		return pkg, nil
	}
	p := c.all[id]
	if to, moves := c.moves.folder(id); moves && !p.there() && c.all[to].there() {
		return c.followed(to, "") // ember moved the folder, and this module is yet to follow
	}

	return c.surfaceOf(id, p, "")
}

// surfaceOf type-checks the listed package p, id in c.done, its imports
// those a package built for the test of forTest has.
func (c *checker) surfaceOf(id string, p *listed, forTest string) (*types.Package, error) {
	if p == nil {
		return nil, fmt.Errorf("%s is not listed", id)
	}
	if !p.there() {
		return nil, errors.New(p.Error.Err)
	}
	syntax, err := c.parse(p, parser.SkipObjectResolution)
	if err != nil {
		return nil, err
	}
	conf := c.configFor(p, forTest)
	conf.IgnoreFuncBodies = true
	conf.Error = func(error) {}
	pkg, _ := conf.Check(p.path(), c.files, syntax, nil) // see above
	c.done[id] = pkg

	return pkg, nil
}

func (c *checker) parse(p *listed, mode parser.Mode) ([]*ast.File, error) {
	var syntax []*ast.File
	for _, name := range p.files() {
		file, err := parser.ParseFile(c.files, name, nil, mode)
		if err != nil {
			return nil, err
		}
		syntax = append(syntax, file)
	}

	return syntax, nil
}

func (c *checker) config(p *listed) *types.Config { return c.configFor(p, "") }

// configFor is config for a package built for the test of forTest, which
// imports what that test builds again.
func (c *checker) configFor(p *listed, forTest string) *types.Config {
	conf := &types.Config{
		Importer:    imports{checker: c, of: p, forTest: forTest},
		Sizes:       c.sizes,
		FakeImportC: true,
	}
	if p.Module != nil && p.Module.GoVersion != "" {
		conf.GoVersion = "go" + p.Module.GoVersion
	}

	return conf
}

// imports are the packages one package imports: of, or one built for the
// test of forTest where of is not listed as such.
type imports struct {
	checker *checker
	of      *listed
	forTest string
}

func (i imports) Import(path string) (*types.Package, error) {
	id := path
	if mapped, ok := i.of.ImportMap[path]; ok {
		id = mapped
	}
	forTest := i.of.ForTest
	if forTest == "" {
		forTest = i.forTest
	}
	if forTest == "" {
		return i.checker.surface(id)
	}

	return i.checker.surfaceForTest(id, forTest)
}
