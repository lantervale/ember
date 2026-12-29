package ui_test

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/lantervale/ember/html"
	"github.com/lantervale/ember/ui"
)

// typedPage is a page for browsers with a field that is typed in, and another to go to.
func typedPage(t *testing.T, field *ui.Node) (*live, *ui.Node) {
	t.Helper()
	other := html.Button(ui.Text("other"))
	l := spacePage(t, field, other)

	return l, other
}

// TestAPageWritesToAFieldThatIsTypedIn has a page write once "abc" was typed. The answers are
// Chrome 158's: the text and the caret, the same once "x" is typed after, and whether the field
// changed as it is left, without that "x" and with it.
func TestAPageWritesToAFieldThatIsTypedIn(t *testing.T) {
	type held struct {
		text  string
		caret int
	}
	cases := map[string]struct {
		write         func(d *ui.Document, n *ui.Node)
		written, then held
		unchanged     bool
	}{
		"nothing": {
			write:   func(*ui.Document, *ui.Node) {},
			written: held{"abc", 3},
			then:    held{"abcx", 4},
		},
		"capitals": {
			write:   func(d *ui.Document, n *ui.Node) { d.SetValue(n, strings.ToUpper(d.Value(n))) },
			written: held{"ABC", 3},
			then:    held{"ABCx", 4},
		},
		"the same, the caret within": {
			write: func(d *ui.Document, n *ui.Node) {
				d.SetSelectionRange(n, 1, 1)
				d.SetValue(n, "abc")
			},
			written: held{"abc", 1},
			then:    held{"axbc", 2},
		},
		"a longer text": {
			write:   func(d *ui.Document, n *ui.Node) { d.SetValue(n, "abc-def") },
			written: held{"abc-def", 7},
			then:    held{"abc-defx", 8},
		},
		"what it held as it was entered": {
			write:     func(d *ui.Document, n *ui.Node) { d.SetValue(n, "") },
			written:   held{"", 0},
			then:      held{"x", 1},
			unchanged: true,
		},
	}
	fields := map[string]func() *ui.Node{
		"input":    func() *ui.Node { return html.Input() },
		"textarea": func() *ui.Node { return html.Textarea() },
	}

	for kind, field := range fields {
		for name, c := range cases {
			t.Run(kind+", "+name, func(t *testing.T) {
				n := field()
				l, other := typedPage(t, n)
				holds := func() held {
					caret, _ := l.doc.SelectionRange(n)
					return held{l.doc.Value(n), caret}
				}
				changedOnLeaving := func() bool {
					l.changes = nil
					l.doc.Focus(other)
					l.frames(2)
					return len(l.changes) == 1
				}

				l.typed("abc")
				c.write(l.doc, n)
				l.frames(2)
				assert.Equal(t, c.written, holds())
				assert.Equal(t, !c.unchanged, changedOnLeaving())

				l.doc.SetValue(n, "")
				l.doc.Focus(n)
				l.frames(1)
				l.typed("abc")
				c.write(l.doc, n)
				l.typed("x")
				assert.Equal(t, c.then, holds())
				assert.True(t, changedOnLeaving())
			})
		}
	}
}

// TestAGamesFieldKeepsWhatItsPlayerTypes writes to it from outside its own events.
func TestAGamesFieldKeepsWhatItsPlayerTypes(t *testing.T) {
	n := html.Input()
	l := liveDoc(t, n)
	l.doc.Focus(n)
	l.frames(1)
	l.typed("abc")

	l.doc.SetValue(n, "written")

	assert.Equal(t, "abc", l.doc.Value(n))
}
