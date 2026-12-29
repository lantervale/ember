package ui

import (
	"fmt"

	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/input"
	"github.com/lantervale/ember/internal/dom"
)

// Page is for reading web pages: it has the Document show the page of a document node
// (dom.NewOfKind), whose html, body and all they hold are the program's to make and to
// change. The Document shows the first element of the node, of any name, adds nothing to it
// and copies nothing. When html or body is replaced, the next frame shows the new one:
// HTML and Body give it at once, and the page stays scrolled where it was.
//
// An event of a Document made so goes up to the document node, as in a browser. A callback
// that must outlive a body goes there: ui.OnKey(heard).Apply(document).
//
// It panics when document is of another kind, and when a Document shows it already.
func Page(document *Node) DocumentOption {
	return func(d *Document) {
		if kind := dom.KindOf(document); kind != dom.KindDocument {
			panic(fmt.Sprintf("ui: Page takes a document node, not a %s", document.TagName()))
		}
		if dom.Data(document).Root() {
			panic("ui: Page: a Document shows this page already")
		}

		dom.Data(document).SetRoot(true)
		d.page = document
		d.lone = d.current
		d.current.body.Remove()
		d.settleTop()
	}
}

// topNodes are an html and a body.
type topNodes struct{ html, body *Node }

// makeTop gives d an html and a body of its own.
func (d *Document) makeTop() {
	html, body := dom.NewElement(dom.HTML), dom.NewElement(dom.Body)
	html.Append(body)
	dom.Data(html).SetRoot(true)

	d.current = topNodes{html: html, body: body}
}

// top is the root element: in a page given, its html as it stands.
func (d *Document) top() *Node {
	d.settleTop()

	return d.current.html
}

// pageBody is the body: in a page given, its html's as it stands.
func (d *Document) pageBody() *Node {
	d.settleTop()

	return d.current.body
}

// unfocused is the node a key goes to, and an event about the whole page, while no element
// has the focus: the body, else the html, else the document node.
func (d *Document) unfocused() *Node {
	switch {
	case d.pageBody() != d.lone.body:
		return d.current.body
	case d.current.html != d.lone.html:
		return d.current.html
	}

	return d.page
}

// settleTop has html and body be those of the page given, which a program may have replaced
// since. It does nothing in a page of the Document's own.
func (d *Document) settleTop() {
	if d.page == nil {
		return
	}

	html := firstElement(d.page)
	if html == nil {
		html = d.lone.html
	}
	if html != d.current.html {
		d.takeTop(html)
	}
	if above := dom.Data(d.page); above.Dirty&dom.DirtyTree != 0 {
		// it may be the html it had, put back: its box went when it was taken out, and the engine
		// does not look at the document node, which is marked for another
		above.Dirty = 0
		dom.Data(html).Dirty |= dom.DirtyLayout
	}

	d.current.body = bodyIn(html)
	if d.current.body == nil {
		d.current.body = d.lone.body
	}
}

// sayDevice writes on the html the device a person last used, which the kit's hints read. A page
// given is its program's, and nothing is written there.
func (d *Document) sayDevice(in *input.State) {
	if d.page == nil {
		dom.SetSelectorAttr(d.current.html, "data-input-device", in.LastDevice().String())
	}
}

func firstElement(n *Node) *Node {
	for c := range dom.ChildrenOf(n) {
		if dom.IsElement(c) {
			return c
		}
	}

	return nil
}

// bodyIn is the first body of html, nil for none, and where html is no html.
func bodyIn(html *Node) *Node {
	if dom.TagOf(html) != dom.HTML {
		return nil
	}
	for c := range dom.ChildrenOf(html) {
		if dom.TagOf(c) == dom.Body {
			return c
		}
	}

	return nil
}

// takeTop makes html the root in the place of the one d had. What is the Document's and kept
// on its root goes to the new one: the language, where the page is scrolled, and what the
// engine shows of its own over the page. A smooth scroll of the page under way stops there, and
// a thumb held lets go.
func (d *Document) takeTop(html *Node) {
	was := d.current.html
	from, to := dom.Data(was), dom.Data(html)
	d.current.html = html
	// the html it had is not styled meanwhile, and is to be again if it comes back
	dom.Data(d.page).Settle(true)

	to.SetRoot(true)
	to.SetSilentNames(from.SilentNames())
	dom.SetLanguage(html, from.Language())
	to.SetScroll(from.Scroll())
	if motion, moving := d.scrolls[was]; moving {
		delete(d.scrolls, was)
		d.scrolls[html] = motion
	}
	if from.Moved() {
		d.noteMoved(html)
	}
	for _, shown := range dom.Carried(was) {
		dom.Drop(shown)
		dom.Carry(html, shown)
	}

	from.SetRoot(false)
	from.SetSilentNames(false)
	from.SetLanguage("")
	from.SetScroll(geom.Vec2{})

	to.Dirty |= dom.DirtyStyle | dom.DirtyTree | dom.DirtyLayout
	d.topped = true
	d.gone = true
}
