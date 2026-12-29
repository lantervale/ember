package ui

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/internal/dom"
)

// blocksIn builds shape in n: b is a block with a word and margins, e an empty one, t a text,
// w white space, i an inline element, f a float, o a placed element, s a script, and what
// stands between brackets is in a block of its own, with margins and no edge. It returns
// what it made but for the scripts.
func blocksIn(n *Node, shape string, scripts bool) []*Node {
	var made []*Node
	add := func(tag dom.Tag, class, text string) {
		c := element(tag, Class(class))
		if text != "" {
			c.Append(dom.NewText(text))
		}
		n.Append(c)
		made = append(made, c)
	}
	for _, kind := range shape {
		switch kind {
		case 'b':
			add(dom.Div, "block", "word")
		case 'e':
			add(dom.Div, "block", "")
		case 'i':
			add(dom.Span, "inline", "inline ")
		case 'f':
			add(dom.Div, "float", "f")
		case 'o':
			add(dom.Div, "out", "o")
		case 't':
			n.Append(dom.NewText("text "))
		case 'w':
			n.Append(dom.NewText("\n  "))
		case 's':
			if scripts {
				n.Append(Element("script", Text("run()")))
			}
		case '[':
			add(dom.Div, "holder", "")
			n = made[len(made)-1]
		case ']':
			n = n.Parent()
		}
	}

	return made
}

func TestMarginsCollapseThroughAScript(t *testing.T) {
	const sheet = `
		.block { margin: 11px 0 17px; }
		.holder { margin: 5px 0 23px; }
		.float { float: left; width: 20px; height: 9px; }
		.out { position: absolute; }
	`
	size := geom.V2(400, 300)
	for _, shape := range []string{
		"sb", "bs", "bsb", "s", "sws", "[sb]", "[bs]", "[s]", "[s]b", "b[s]b", "[[sb]s]b", "bsesb", "[ses]b",
		"wswbwswbwsw", "[wswbwsw]wswb", "[wsw]b", "tsb", "bst", "bstsb", "tst", "isi", "[isi]sb", "tsisbsts",
		"fsb", "sfsb", "bsfsb", "osb", "sosb", "tsfst", "tsost", "b[wsw]b", "[wswbwsw]", "bwswtwswb", "wswtwsw",
	} {
		plain, scripted := usualDocument(sheetText(sheet)), usualDocument(sheetText(sheet))
		want := blocksIn(plain.Body(), shape, false)
		got := blocksIn(scripted.Body(), shape, true)

		plain.Layout(size)
		scripted.Layout(size)

		assert.Equal(t, plain.BorderBox(plain.Body()), scripted.BorderBox(scripted.Body()), "%s, the body", shape)
		for i := range want {
			assert.Equal(t, plain.BorderBox(want[i]), scripted.BorderBox(got[i]), "%s, element %d", shape, i)
		}
	}
}
