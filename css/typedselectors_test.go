package css_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/lantervale/ember/css"
	"github.com/lantervale/ember/internal/dom"
	"github.com/lantervale/ember/ui/selector"
)

func menuPage() []*dom.Node {
	page := dom.NewElement(dom.Div)
	page.SetAttr("id", "page")
	menu := dom.NewElement(dom.Ul)
	menu.SetAttr("id", "menu")
	menu.AddClass("list")
	custom := dom.NewNamedElement("x-note")
	custom.AddClass("item")
	after := dom.NewElement(dom.P)
	page.Append(menu, custom, after)

	for _, class := range []string{"item", "off", "item"} {
		row := dom.NewElement(dom.Li)
		row.AddClass(class)
		menu.Append(row)
	}
	link := dom.NewElement(dom.A)
	link.SetAttr("href", "manual.PDF")
	menu.Children()[2].Append(link)

	var all []*dom.Node
	dom.Walk(page, func(n *dom.Node) bool {
		all = append(all, n)
		return true
	})

	return all
}

func TestASelectorBuiltInGoIsItsText(t *testing.T) {
	item := selector.Class("item")
	off := selector.Class("off")
	menu := selector.ID("menu")
	pdf := selector.Attr("href").Ends(".pdf").CaseInsensitive()

	tests := map[string]selector.Selector{
		`*`:                           selector.Any(),
		`li`:                          selector.Tag("LI"),
		`x-note.item`:                 selector.Tag("x-note").Class("item"),
		`.item`:                       item,
		`#menu.list`:                  menu.Class("list"),
		`[href$=".pdf" i]`:            selector.Any().Attr(pdf),
		`#menu > .item`:               menu.Child(item),
		`#page a`:                     selector.ID("page").Descendant(selector.Tag("a")),
		`.item + .off`:                item.Next(off),
		`.item ~ li`:                  item.Later(selector.Tag("li")),
		`#page > #menu .item > a`:     selector.ID("page").Child(menu).Descendant(item.Child(selector.Tag("a"))),
		`li:is(.off, #menu > .item)`:  selector.Tag("li").Is(off, menu.Child(item)),
		`li:where(.off)`:              selector.Tag("li").Where(off),
		`li:not(.off, x-note)`:        selector.Tag("li").Not(off, selector.Tag("x-note")),
		`:has(a)`:                     selector.Any().Has(selector.Descendant, selector.Tag("a")),
		`li:has(> a[href$=".pdf" i])`: selector.Tag("li").Has(selector.Child, selector.Tag("a").Attr(pdf)),
		`.item:has(+ .off, + x-note)`: item.Has(selector.Next, off, selector.Tag("x-note")),
		`#menu:has(~ p)`:              menu.Has(selector.Later, selector.Tag("p")),
		`.\31 st`:                     selector.Class("1st"),
	}

	for text, built := range tests {
		t.Run(text, func(t *testing.T) {
			parsed, err := css.ParseSelectors(text)
			require.NoError(t, err)
			read := parsed[0]

			assert.Equal(t, text, built.String())
			assert.Equal(t, text, read.String())
			assert.Equal(t, text, css.SelectorText(built))
			assert.Equal(t, read.Specificity(), built.Specificity())
			for _, e := range menuPage() {
				assert.Equal(t, read.Matches(e), built.Matches(e), "%s.%v", e.TagName(), dom.ClassNames(e))
			}
		})
	}
}

func TestTheTextOfAReadSelectorIsCanonicalAndItsWrittenOneKept(t *testing.T) {
	tests := map[string]struct{ canonical, written string }{
		`.a#b`:                   {`#b.a`, `.a#b`},
		`*.a`:                    {`.a`, `.a`},
		`A:any-link`:             {`a:link`, `A:any-link`},
		`P:HOVER:nth-child(odd)`: {`p:hover:nth-child(2n+1)`, `P:HOVER:nth-child(2n+1)`},
		`:heading(1,2)`:          {`:heading(1, 2)`, `:heading(1,2)`},
		`p:lang(en):dir(LTR)`:    {`p:lang(en):dir(ltr)`, `p:lang(en):dir(LTR)`},
		`:scope > *::before`:     {`:scope > ::before`, `:scope > ::before`},
		`*::before`:              {`::before`, `::before`},
	}

	for text, want := range tests {
		t.Run(text, func(t *testing.T) {
			read, err := css.ParseSelectors(text)
			require.NoError(t, err)

			assert.Equal(t, want.canonical, read[0].String())
			assert.Equal(t, want.written, css.SelectorText(read[0]))
		})
	}
}
