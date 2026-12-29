package ui_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/lantervale/ember/dom"
	"github.com/lantervale/ember/html"
	"github.com/lantervale/ember/input"
	"github.com/lantervale/ember/ui"
)

// tiedPage is what HTML's parser makes of tiedMarkup: the form f stands empty in the table, and
// the fields in the cell are tied to it.
type tiedPage struct {
	table, body, cell    *ui.Node
	f, g, aside, another *ui.Node
	field, send, reset   *ui.Node
	nodes                []*ui.Node
	// heard are the ids of the forms submitted.
	heard []string
}

const tiedMarkup = `<!doctype html><table id=table><form id=f><tbody id=body><tr><td id=cell>
	<input id=field name=n value=written required><button id=send name=b>Send</button>
	<button id=reset type=reset>Reset</button></table></form>
	<form id=g></form><div id=aside></div><table id=another></table>`

func newTiedPage() *tiedPage {
	p := &tiedPage{
		f:       html.Form(ui.ID("f")),
		g:       html.Form(ui.ID("g")),
		aside:   html.Div(),
		another: html.Table(),
		field:   html.Input(ui.ID("field"), ui.Attr("name", "n"), ui.Value("written"), ui.Attr("required", "")),
		send:    html.Button(ui.Text("Send")),
		reset:   html.Button(ui.Type("reset"), ui.Text("Reset")),
	}
	p.cell = html.Td(p.field, p.send, p.reset)
	p.body = html.Tbody(html.Tr(p.cell))
	p.table = html.Table(p.f, p.body)
	for _, form := range []*ui.Node{p.f, p.g} {
		ui.OnSubmit(func() { p.heard = append(p.heard, form.ID()) }).Apply(form)
	}
	for _, field := range []*ui.Node{p.field, p.send, p.reset} {
		dom.SetFormOf(field, p.f)
	}
	p.nodes = []*ui.Node{p.table, p.g, p.aside, p.another}

	return p
}

func TestAFieldTiedToAFormIsOneOfItsFields(t *testing.T) {
	p := newTiedPage()
	l := liveDoc(t, p.nodes...)

	l.clickAt(p.field)
	l.typed("a")
	l.key(input.KeyEnter)
	assert.Contains(t, l.clicks, p.send, "Enter clicks the form's button")
	assert.Equal(t, []string{"f"}, p.heard)

	l.doc.SetValue(p.field, "")
	l.clickAt(p.send)
	assert.Equal(t, []string{"f"}, p.heard, "a field left empty holds the form back")

	assert.Empty(t, attributesNamed(p.field, "form"), "nothing is written for the page to find")
}

func attributesNamed(n *ui.Node, name string) []string {
	var found []string
	for a := range dom.AttributesOf(n) {
		if a.Name == name {
			found = append(found, a.Value)
		}
	}

	return found
}

// tieChange is a change of tiedPage, by a script and here, and the form the field is of after.
type tieChange struct {
	name, script string
	change       func(p *tiedPage)
	want         string
}

func tieChanges() []tieChange {
	return []tieChange{
		{"as it was read", ``, func(*tiedPage) {}, "f"},
		{"the field is elsewhere", `aside.append(field)`, func(p *tiedPage) { p.aside.Append(p.field) }, ""},
		{"the field out and in", `cell.append(field)`, func(p *tiedPage) { p.cell.Append(p.field) }, ""},
		{"the field in another form", `g.append(field)`, func(p *tiedPage) { p.g.Append(p.field) }, "g"},
		{"the form is elsewhere", `aside.append(f)`, func(p *tiedPage) { p.aside.Append(p.f) }, ""},
		{"the form is taken out", `f.remove()`, func(p *tiedPage) { p.f.Remove() }, ""},
		{"both move in their table", `aside.append(table)`, func(p *tiedPage) { p.aside.Append(p.table) }, "f"},
		{"both are out in their table", `table.remove()`, func(p *tiedPage) { p.table.Remove() }, "f"},
		{"the rows are in another table", `another.append(body)`, func(p *tiedPage) { p.another.Append(p.body) }, ""},
		{
			"a form attribute of another", `field.setAttribute("form", "g")`,
			func(p *tiedPage) { p.field.SetAttr("form", "g") }, "g",
		},
		{
			"a form attribute written and taken away", `field.setAttribute("form", "g"); field.removeAttribute("form")`,
			func(p *tiedPage) { p.field.SetAttr("form", "g"); p.field.RemoveAttr("form") }, "",
		},
		{
			"a form attribute of no form", `field.setAttribute("form", "none")`,
			func(p *tiedPage) { p.field.SetAttr("form", "none") }, "",
		},
		{
			"the text of the cell is set", `cell.textContent = "x"`,
			func(p *tiedPage) { p.cell.SetText("x") }, "",
		},
	}
}

func TestATieEndsAsHTMLHasIt(t *testing.T) {
	for _, c := range tieChanges() {
		t.Run(c.name, func(t *testing.T) {
			p := newTiedPage()
			l := liveDoc(t, p.nodes...)

			c.change(p)

			assert.Equal(t, c.want, formOf(l, p))
		})
	}
}

// formOf is the id of the form the field is of, "" for none: the one whose submission it is asked
// in. A field out of the page is put back with all it stands in, which ends no tie.
func formOf(l *live, p *tiedPage) string {
	top := p.field
	for top.Parent() != nil {
		top = top.Parent()
	}
	if top != l.doc.HTML() {
		l.doc.Body().Append(top)
	}

	p.send.Remove()
	p.heard = nil
	l.doc.Focus(p.field)
	l.frames(2)
	l.key(input.KeyEnter)
	if len(p.heard) == 0 {
		return ""
	}

	return p.heard[0]
}
