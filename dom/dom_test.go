package dom_test

import (
	"go/ast"
	"go/doc"
	"go/parser"
	"go/token"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/lantervale/ember/dom"
	engine "github.com/lantervale/ember/internal/dom"
)

// forApps are the names an app's developer is shown first. Each other one says it is not for
// them (decision 0322).
var forApps = []string{"NewElement", "NewText", "Node"} //nolint:gochecknoglobals // the guarded list

// forPages are the names a reader of web pages needs.
var forPages = []string{ //nolint:gochecknoglobals // the guarded list
	"AssignedTo", "AttachShadow", "AttrNS", "Attribute", "Attribute.Local", "AttributesOf", "ContentOf", "FirstChild",
	"FormOf", "HostOf",
	"Kind", "KindCDATA", "KindComment", "KindDoctype", "KindDocument", "KindElement", "KindFragment",
	"KindInstruction", "KindOf", "KindText",
	"LastChild", "MarkDefined", "MoveBefore", "NamespaceOf", "NewElementNS", "NewOfKind", "NextSibling", "PreviousSibling",
	"RefOf", "RemoveAttrNS", "ReplaceAttrNS", "SetAttrNS", "SetFormOf", "SetRef", "ShadowOf", "SlotOf",
}

// methods are what a node shows after its dot: what an app needs, and no more (decision 0322).
var methods = []string{ //nolint:gochecknoglobals // the guarded list
	"AddClass", "Append", "Apply", "Attr", "ByID", "Children", "Descendants", "HasClass", "ID", "InsertBefore",
	"IsText", "Parent", "Remove", "RemoveAttr", "RemoveClass", "SetAttr", "SetText", "TagName", "Text",
}

func TestANodeHasTheMethodsAnAppNeeds(t *testing.T) {
	node := reflect.TypeFor[*dom.Node]()

	var found []string
	for i := range node.NumMethod() {
		found = append(found, node.Method(i).Name)
	}

	assert.ElementsMatch(t, methods, found)
}

func TestEachNameSaysWhomItIsFor(t *testing.T) {
	const mark = "For reading web pages: "
	var apps, pages []string

	for name, comment := range documented(t) {
		if strings.HasPrefix(comment, mark) {
			pages = append(pages, name)

			continue
		}
		apps = append(apps, name)
	}

	assert.ElementsMatch(t, forApps, apps)
	assert.ElementsMatch(t, forPages, pages)
}

// documented is the doc comment of each public name of the package.
func documented(t *testing.T) map[string]string {
	t.Helper()
	names, err := filepath.Glob("*.go")
	require.NoError(t, err)

	files := token.NewFileSet()
	var parsed []*ast.File
	for _, name := range names {
		if strings.HasSuffix(name, "_test.go") {
			continue
		}
		file, parseErr := parser.ParseFile(files, name, nil, parser.ParseComments)
		require.NoError(t, parseErr)
		parsed = append(parsed, file)
	}
	pkg, err := doc.NewFromFiles(files, parsed, "github.com/lantervale/ember/dom")
	require.NoError(t, err)

	comments := map[string]string{}
	for _, group := range pkg.Consts {
		for _, name := range group.Names {
			comments[name] = group.Doc
		}
	}
	functions := slices.Clone(pkg.Funcs)
	for _, kind := range pkg.Types {
		comments[kind.Name] = kind.Doc
		functions = append(functions, kind.Funcs...)
		for _, method := range kind.Methods {
			comments[kind.Name+"."+method.Name] = method.Doc
		}
	}
	for _, function := range functions {
		comments[function.Name] = function.Doc
	}

	return comments
}

func TestAnElementIsMadeByItsName(t *testing.T) {
	div := dom.NewElement("div")
	assert.Equal(t, engine.TagOf(dom.NewElementNS(htmlSpace, "div")), engine.TagOf(div))
	assert.Equal(t, engine.TagOf(div), engine.TagOf(dom.NewElement("DIV")), "in any case")

	assert.Equal(t, htmlSpace, dom.NamespaceOf(div))

	own := dom.NewElement("x-Card")
	own.Append(dom.NewText("one"))
	assert.Equal(t, "x-card", own.TagName())
	assert.Equal(t, "one", own.Text())
}

func TestANodeKeepsWhatTheProgramGivesIt(t *testing.T) {
	type record struct{ number int }
	n := dom.NewElement("p")
	assert.Nil(t, dom.RefOf(n))

	mine := &record{number: 1}
	dom.SetRef(n, mine)
	dom.NewElement("div").Append(n)

	assert.Same(t, mine, dom.RefOf(n))
	dom.SetRef(n, nil)
	assert.Nil(t, dom.RefOf(n))
}

func TestANodeKnowsItsNeighbours(t *testing.T) {
	list := dom.NewElementNS(htmlSpace, "ul")
	assert.Nil(t, dom.FirstChild(list))
	assert.Nil(t, dom.LastChild(list))

	one := dom.NewElementNS(htmlSpace, "li")
	two := dom.NewElementNS(htmlSpace, "li")
	list.Append(one, two)

	assert.Same(t, one, dom.FirstChild(list))
	assert.Same(t, two, dom.LastChild(list))
	assert.Same(t, two, dom.NextSibling(one))
	assert.Same(t, one, dom.PreviousSibling(two))
	assert.Nil(t, dom.PreviousSibling(one))
	assert.Nil(t, dom.NextSibling(two))
}
