package cascade //nolint:testpackage // builds the engine's typed article beside its private knobs

import (
	"fmt"
	"testing"

	"github.com/lantervale/ember/internal/computed"
	"github.com/lantervale/ember/internal/dom"
	"github.com/lantervale/ember/internal/rules"
	"github.com/lantervale/ember/ui/selector"
	"github.com/lantervale/ember/ui/style"
)

// typedKinds are the classes c-0 … c-N the typed article's elements take.
const typedKinds = 300

// typedArticle is a page like article()'s, built in Go with a sheet of typed
// rules: no text is parsed. Its rules reach what the cache keys by: descendant
// and child combinators, :hover, ::marker, :nth-child, :not(), :is(), a width
// settled late, and a class on the root that recolours every kind.
func typedArticle(sections int) (*dom.Node, *rules.Sheet) {
	root := page(typedSide(), typedContent(sections))
	root.AddClass("skin-day")
	root.AddClass("feature-a")
	sheet, _ := SheetOf("article", typedArticleRules()...)

	return root, sheet
}

func typedSide() *dom.Node {
	menu := el(dom.Ul, "", "menu")
	for i := range 40 {
		link := with(el(dom.A, "", "link"), dom.NewText(fmt.Sprintf("Item %d", i)))
		menu.Append(with(el(dom.Li, "", "menu-item", kind(i)), link))
	}

	return with(el(dom.Div, "side"), menu)
}

func typedContent(sections int) *dom.Node {
	content := el(dom.Main, "content", "content")
	k := 0
	next := func() string {
		k++

		return kind(k)
	}
	for s := range sections {
		section := el(dom.Section, "", "section", next())
		headline := with(el(dom.Span, "", "headline"), dom.NewText(fmt.Sprintf("Section %d", s)))
		section.Append(with(el(dom.H2, fmt.Sprintf("s%d", s), "heading"), headline))
		if s%3 == 0 {
			section.Append(typedInfobox(next))
		}
		for p := range 6 {
			section.Append(typedParagraph(p, next))
		}
		list := el(dom.Ul, "", next())
		for i := range 3 {
			list.Append(with(el(dom.Li, ""), dom.NewText(fmt.Sprintf("Point %d", i))))
		}
		section.Append(list)
		content.Append(section)
	}
	references := el(dom.Ol, "", "references")
	for i := range 4 {
		references.Append(with(el(dom.Li, ""), dom.NewText(fmt.Sprintf("Ref %d", i))))
	}
	content.Append(references)

	return content
}

func typedInfobox(next func() string) *dom.Node {
	body := el(dom.Tbody, "")
	for r := range 8 {
		key := with(el(dom.Th, ""), dom.NewText(fmt.Sprintf("Key %d", r)))
		value := with(el(dom.Td, ""), with(el(dom.A, ""), dom.NewText("Value")), dom.NewText(" and text"))
		body.Append(with(el(dom.Tr, "", next()), key, value))
	}

	return with(el(dom.Table, "", "infobox"), body)
}

func typedParagraph(p int, next func() string) *dom.Node {
	cite := el(dom.A, "")
	cite.SetAttr("href", fmt.Sprintf("#cite-%d", p))
	cite.Append(dom.NewText(fmt.Sprint(p)))
	reference := with(el(dom.Sup, "", "reference", next()), cite)

	return with(el(dom.P, "", next()),
		dom.NewText("Text "),
		with(el(dom.B, ""), dom.NewText("bold")),
		dom.NewText(" and "),
		with(el(dom.A, ""), dom.NewText("a link")),
		dom.NewText(", "),
		with(el(dom.A, "", "new"), dom.NewText("a new one")),
		dom.NewText(" and "),
		with(el(dom.I, ""), dom.NewText("more")),
		dom.NewText(" words"),
		reference,
		dom.NewText("."))
}

func kind(i int) string {
	return fmt.Sprintf("c-%d", i%typedKinds)
}

func typedArticleRules() []rules.Rule {
	var out []rules.Rule
	for i := range typedKinds {
		c := selector.Class(kind(i))
		tone := style.Hex(fmt.Sprintf("#%06x", i*7919%0xffffff))
		out = append(out,
			style.Rule(selector.Class("skin-night").Descendant(c), style.Color(tone)),
			style.Rule(selector.Class("skin-day").Descendant(c), style.BackgroundColor(tone)),
			style.Rule(selector.Class("feature-off").Descendant(selector.Class("menu")).Descendant(c),
				style.Margin(style.Px(2))).Also(selector.Class(fmt.Sprintf("page-%d", i)).Descendant(c)),
			style.Rule(selector.ID("side").Descendant(c.Hover()).Child(selector.Tag("a")),
				style.Color(style.Hex("#f00"))),
		)
	}
	content := selector.Class("content")
	menuItem := selector.Class("menu-item")
	infobox := selector.Class("infobox")

	return append(out,
		style.Rule(selector.Tag("html").Class("skin-day").Descendant(selector.Tag("body")),
			style.FontSize(style.Px(14)), style.FontFamily("sans-serif")),
		style.Rule(selector.Class("menu"), style.Display(style.DisplayFlex), style.Gap(style.Px(4)),
			style.ListStyleType(style.ListNone)),
		style.Rule(selector.Class("feature-a").Descendant(selector.Class("menu")).Child(menuItem).
			Descendant(selector.Tag("a")),
			style.PaddingXY(style.Px(6), style.Px(2)), style.Color(style.Hex("#36c"))),
		style.Rule(menuItem.Next(menuItem), style.BorderLeft(style.Px(1), style.BorderSolid, style.Hex("#ccc"))),
		style.Rule(content.Descendant(selector.Tag("p")), style.MarginXY(style.Px(0), style.Em(0.5))),
		style.Rule(content.Descendant(selector.Tag("p")).Descendant(selector.Tag("a").Not(selector.Class("new"))),
			style.Color(style.Hex("#36c"))),
		style.Rule(content.Descendant(selector.Tag("a").Class("new")), style.Color(style.Hex("#d33"))),
		style.Rule(infobox, style.Float(style.FloatRight),
			style.Border(style.Px(1), style.BorderSolid, style.Hex("#a2a9b1")),
			style.Width(lateSize(style.Px(220)))),
		style.Rule(infobox.Descendant(selector.Tag("th")), style.PaddingXY(style.Em(0.4), style.Em(0.2))).
			Also(infobox.Descendant(selector.Tag("td"))),
		style.Rule(infobox.Descendant(selector.Tag("tr").NthChild(2, 0)).Descendant(selector.Tag("td")),
			style.BackgroundColor(style.Hex("#f8f9fa"))),
		style.Rule(selector.Tag("ol").Class("references").Child(selector.Tag("li")).Marker(),
			style.Color(style.Hex("#555"))),
		style.Rule(content.Descendant(selector.Tag("h2")).Next(selector.Tag("p")), style.MarginTop(style.Px(0))),
		style.Rule(content.Descendant(selector.Any().Is(selector.Tag("ul"), selector.Tag("ol"))).
			Descendant(selector.Tag("li")),
			style.MarginBottom(style.Em(0.1))),
		style.Rule(selector.Class("section").Child(selector.Class("heading")).Descendant(selector.Class("headline")),
			style.FontSize(style.Em(1.5))),
	)
}

// lateSize is a size settled to size on every element: a late value with
// nothing to parse.
func lateSize(size style.Size) *style.Late[style.Size] {
	return &style.Late[style.Size]{
		For: func(style.Element) (style.Value[style.Size], bool) {
			return style.Value[style.Size]{Specified: size}, true
		},
	}
}

// The typed article is styled by its rules: the menu lays out as a flex row, the
// infobox takes its late width, a hovered menu item's link turns red, and the
// night skin recolours a kind (the first kind's tone is black, so the second).
func TestTheTypedArticleIsStyled(t *testing.T) {
	root, tr, _ := typedArticleStyled(3)
	menu := withClass(root, "menu")[0]
	infobox := withClass(root, "infobox")[0]
	items := withClass(root, "menu-item")
	first, second := items[0], items[1]
	link := first.Children()[0]

	if d := styleOf(menu).Display; d != computed.FlexDisplay {
		t.Errorf("the menu's display is %v, want flex", d)
	}
	if w := styleOf(infobox).Size.Width; w != computed.Px(220) {
		t.Errorf("the infobox's width is %v, want the late 220px", w)
	}
	srgbNear(t, "a menu link, #36c", styleOf(link).Color, [4]float32{0x33 / 255.0, 0x66 / 255.0, 0xcc / 255.0, 1})

	dom.SetState(first, dom.Hover, true)
	root.AddClass("skin-night")
	tr.Compute(root, []*rules.Sheet{typedArticleSheet(t)})

	srgbNear(t, "the hovered item's link, red", styleOf(link).Color, [4]float32{1, 0, 0, 1})
	srgbNear(t, "the second kind under the night skin, its tone #001eef", styleOf(second).Color,
		[4]float32{0, 0x1e / 255.0, 0xef / 255.0, 1})
}

// typedArticleSheet is the typed article's sheet alone.
func typedArticleSheet(t *testing.T) *rules.Sheet {
	t.Helper()
	sheet, warnings := SheetOf("article", typedArticleRules()...)
	if len(warnings) > 0 {
		t.Fatalf("the typed rules warn: %v", warnings)
	}

	return sheet
}
