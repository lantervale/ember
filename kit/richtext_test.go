package kit_test

import (
	"testing"

	"github.com/lantervale/ember/css"
	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/html"
	"github.com/lantervale/ember/internal/dom"
	"github.com/lantervale/ember/internal/usual"
	"github.com/lantervale/ember/kit"
	"github.com/lantervale/ember/ui"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// shape writes n's tree as elements and text, to compare structures: bold and italic ones
// by b and i, others by text, with the colour of one that has another than its parent.
func shape(s *shown, n *ui.Node) string {
	if n.IsText() {
		return n.Text()
	}

	name := "text"
	switch {
	case n.HasClass("kit-bold"):
		name = "b"
	case n.HasClass("kit-italic"):
		name = "i"
	}

	text := "<" + name
	colour := computed(s, n, "color")
	if colour != computed(s, n.Parent(), "color") {
		text += " " + colour
	}
	text += ">"
	for _, c := range n.Children() {
		text += shape(s, c)
	}

	return text + "</" + name + ">"
}

func TestRichTextReadsItsTags(t *testing.T) {
	cases := map[string]string{
		"plain":              "<text>plain</text>",
		"a [b]bold[/b] word": "<text>a <b>bold</b> word</text>",
		"[i]it[/i] and [color=#ffce76]gold[/color]": "<text><i>it</i> and <text #ffce76>gold</text></text>",
		"[b]a[i]b[/b]c[/i]":                         "<text><b>a<i>b</i></b><i>c</i></text>",
		"[color=rebeccapurple]x[/color]":            "<text><text #663399>x</text></text>",
		"[color= Tomato ]x[/color]":                 "<text><text #ff6347>x</text></text>",
		"[color=canvastext]x[/color]":               "<text>[color=canvastext]x[/color]</text>",
		"[color=rgb(1, 2, 3)]x[/color]":             "<text>[color=rgb(1, 2, 3)]x[/color]</text>",
		"[u]under[/u] [color=nope]x[/color]":        "<text>[u]under[/u] [color=nope]x[/color]</text>",
		"[/b]stray":                                 "<text>[/b]stray</text>",
		"[b]unclosed":                               "<text><b>unclosed</b></text>",
	}
	for src, want := range cases {
		text := kit.RichText(src)
		s := show(t, text)

		assert.Equal(t, want, shape(s, text), src)
	}
}

func TestRichTextTextIsPlainAndShortcodesExpand(t *testing.T) {
	r := kit.RichText("[b]Gold[/b] :star: found", kit.ExpandShortcodes())
	assert.Equal(t, "Gold ⭐ found", r.Text())
	assert.Equal(t, "Gold :star: found", kit.RichText("[b]Gold[/b] :star: found").Text(), "kept without ExpandShortcodes")
	l := kit.Label("hi :wave:", kit.ExpandShortcodes())
	assert.Equal(t, "hi 👋", l.Text(), "Label takes it too")
}

func TestRichTextWrapsAsALabel(t *testing.T) {
	d := usual.Document(kit.Theme())
	src := "The [b]quick[/b] brown [i]fox[/i] jumps over the [color=#ffce76]lazy dog[/color]"
	one := kit.RichText(src)
	wrapped := kit.RichText(src, ui.Class("kit-wrap"))
	d.Body().Append(html.Div(css.Style("width: 120px"), one), html.Div(css.Style("width: 120px"), wrapped))
	d.Layout(geom.V2(400, 300))
	assert.Greater(t, d.BorderBox(one).W, float32(120), "one line, past its box")
	assert.Equal(t, float32(120), d.BorderBox(wrapped).W)
	assert.Greater(t, d.BorderBox(wrapped).H, 2*d.BorderBox(one).H)
	var strong *dom.Node
	wrapped.Walk(func(n *dom.Node) bool {
		if n.HasClass("kit-bold") {
			strong = n
		}
		return true
	})
	assert.NotNil(t, strong)
	assert.Empty(t, d.Warnings())
}

func TestSetRichKeepsTheTagsAndShortcodes(t *testing.T) {
	n := kit.RichText("plain", kit.ExpandShortcodes())
	kit.SetRich(n, "[b]Gold[/b] :coin:")
	require.NotEmpty(t, n.Children())
	assert.True(t, n.Children()[0].HasClass("kit-bold"))
	assert.Equal(t, "Gold", n.Children()[0].Text())
	assert.NotContains(t, n.Text(), ":coin:")
}

func TestRichTextIsBoldAndItalic(t *testing.T) {
	text := kit.RichText("[b]Gold[/b][i]found[/i]")
	s := show(t, text)
	bold, italic := text.Children()[0], text.Children()[1]

	assert.Equal(t, "700", computed(s, bold, "font-weight"))
	assert.Equal(t, "italic", computed(s, italic, "font-style"))
}
