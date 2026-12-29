package ui_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/lantervale/ember/dom"
	"github.com/lantervale/ember/html"
	"github.com/lantervale/ember/ui"
)

// whosePage is a page with a form in it, a field in that form, and a second form beside it. No
// Document shows it.
type whosePage struct {
	document, body      *ui.Node
	outer, other, field *ui.Node
}

func newWhosePage() *whosePage {
	p := &whosePage{
		document: dom.NewOfKind(dom.KindDocument, "", ""),
		body:     dom.NewElement("body"),
		field:    html.Input(ui.ID("field")),
		other:    html.Form(ui.ID("other")),
	}
	p.outer = html.Form(ui.ID("outer"), p.field)
	p.body.Append(p.outer, p.other)
	root := dom.NewElement("html")
	root.Append(p.body)
	p.document.Append(root)

	return p
}

// whoseCase is a change of whosePage, by a script and here, and the form the field is of then.
type whoseCase struct {
	name, script string
	change       func(p *whosePage)
	want         string
}

func whoseCases() []whoseCase {
	names := func(id string) func(p *whosePage) {
		return func(p *whosePage) { p.field.SetAttr("form", id) }
	}

	return []whoseCase{
		{"it is inside one", ``, func(*whosePage) {}, "outer"},
		{"it names another", `field.setAttribute("form", "other")`, names("other"), "other"},
		{"it names none there is", `field.setAttribute("form", "none")`, names("none"), ""},
		{"it names nothing", `field.setAttribute("form", "")`, names(""), ""},
		{"it names what is no form", `field.setAttribute("form", "field")`, names("field"), ""},
		{
			"something else has the id first",
			`const first = document.createElement("p");
			first.id = "other";
			document.body.prepend(first);
			field.setAttribute("form", "other")`,
			func(p *whosePage) {
				p.body.InsertBefore(html.P(ui.ID("other")), p.outer)
				p.field.SetAttr("form", "other")
			},
			"",
		},
		{
			"it is in no page, where a name counts for nothing",
			`field.setAttribute("form", "other"); outer.remove()`,
			func(p *whosePage) {
				p.field.SetAttr("form", "other")
				p.outer.Remove()
			},
			"outer",
		},
		{
			"it is in a shadow tree, and names a form out of it",
			`const host = document.createElement("div");
			document.body.append(host);
			host.attachShadow({mode: "open"}).append(field);
			field.setAttribute("form", "other")`,
			func(p *whosePage) {
				p.shadow().Append(p.field)
				p.field.SetAttr("form", "other")
			},
			"",
		},
		{
			"it names a form of its shadow tree",
			`const host = document.createElement("div");
			document.body.append(host);
			host.attachShadow({mode: "open"}).append(field, other);
			field.setAttribute("form", "other")`,
			func(p *whosePage) {
				p.shadow().Append(p.field, p.other)
				p.field.SetAttr("form", "other")
			},
			"other",
		},
	}
}

func (p *whosePage) shadow() *ui.Node {
	host := html.Div()
	p.body.Append(host)

	return dom.AttachShadow(host)
}

func TestAFieldIsOfTheFormHTMLGivesIt(t *testing.T) {
	for _, c := range whoseCases() {
		t.Run(c.name, func(t *testing.T) {
			p := newWhosePage()

			c.change(p)

			got := ""
			if form := dom.FormOf(p.field); form != nil {
				got = form.ID()
			}
			assert.Equal(t, c.want, got)
		})
	}
}

func TestATieComesBeforeTheFormAFieldIsIn(t *testing.T) {
	p := newWhosePage()

	dom.SetFormOf(p.field, p.other)
	assert.Same(t, p.other, dom.FormOf(p.field))

	dom.SetFormOf(p.field, nil)
	assert.Same(t, p.outer, dom.FormOf(p.field))
}
