package css //nolint:testpackage // uses the package's unexported test helpers (page, styleOf)

import (
	"fmt"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/lantervale/ember/internal/cascade"
	"github.com/lantervale/ember/internal/computed"
	"github.com/lantervale/ember/internal/dom"
	"github.com/lantervale/ember/internal/rules"
	"github.com/lantervale/ember/ui/selector"
	"github.com/lantervale/ember/ui/style"
)

// What BrowserSheets changes in the default look, read off the computed styles.

func TestABrowsersSheetsStartFromContentBoxWidths(t *testing.T) {
	kinds := map[string]*dom.Node{}
	var kids []*dom.Node
	add := func(name string, n *dom.Node) {
		kinds[name] = n
		kids = append(kids, n)
	}
	for _, tag := range []dom.Tag{dom.Div, dom.P, dom.Textarea, dom.Img, dom.Hr, dom.Input, dom.Button, dom.Select,
		dom.Table, dom.Progress, dom.Meter} {
		add(tag.String(), dom.NewElement(tag))
	}
	for _, typ := range []string{"text", "range", "checkbox", "radio", "button", "submit", "reset", "search"} {
		in := dom.NewElement(dom.Input)
		in.SetAttr("type", typ)
		add("input "+typ, in)
	}
	root := page(kids...)
	border := map[string]bool{"button": true, "select": true, "table": true, "progress": true, "meter": true,
		"input checkbox": true, "input radio": true, "input button": true, "input submit": true, "input reset": true,
		"input search": true}
	tr := cascade.NewTransitions()
	tr.BrowserSheets()
	tr.Compute(root, nil)
	for name, n := range kinds {
		if got := styleOf(n).BoxSizing == computed.BorderBox; got != border[name] {
			t.Errorf("%s: border-box %v, want %v", name, got, border[name])
		}
	}
	root.Walk(func(n *dom.Node) bool { dom.Data(n).Style = nil; return true })
	cascade.NewTransitions().Compute(root, nil)
	for name, n := range kinds {
		if styleOf(n).BoxSizing != computed.BorderBox {
			t.Errorf("%s: without the option every box is sized by its border", name)
		}
	}
}

// The browser's monospace is 13px where no absolute size is set, as Chrome's:
// the values are set typed, no text is parsed.
func TestABrowsersDefaultMonospaceIs13PxWhereItsSizeIsNotAbsolute(t *testing.T) {
	const mono = "monospace"
	want := map[*dom.Node]float32{}
	names := map[*dom.Node]string{}
	var given []rules.Rule
	count := 0
	styled := func(kids []*dom.Node, settings ...style.Setting) *dom.Node {
		count++
		n := el(dom.Div, fmt.Sprintf("n%d", count))
		n.Append(kids...)
		given = append(given, style.Rule(selector.ID(n.ID()), settings...))

		return n
	}
	sized := func(size float32, name string, n *dom.Node) *dom.Node {
		want[n], names[n] = size, name

		return n
	}

	alone := sized(13, "alone", styled([]*dom.Node{
		sized(26, "at 2em", styled(nil, style.FontSize(style.Em(2)))),
		sized(16, "back in another family", styled(nil, style.FontFamily("serif"))),
	}, style.FontFamily(mono)))
	root := page(
		alone,
		styled([]*dom.Node{
			sized(20, "under an absolute size", styled(nil, style.FontFamily(mono))),
		}, style.FontSize(style.Px(20))),
		sized(16, "beside another family", styled(nil, style.FontFamily([]string{mono, mono}))),
		styled([]*dom.Node{
			sized(26, "under 2em", styled(nil, style.FontFamily(mono))),
		}, style.FontSize(style.Em(2))),
		sized(20, "x-large", styled(nil, style.FontFamily(mono), style.FontSize(style.FontSizeXLarge))),
		sized(12, "small", styled(nil, style.FontFamily(mono), style.FontSize(style.FontSizeSmall))),
		sized(39, "xxx-large", styled(nil, style.FontFamily(mono), style.FontSize(style.FontSizeXXXLarge))),
		sized(15.6, "larger", styled(nil, style.FontFamily(mono), style.FontSize(style.FontSizeLarger))),
		sized(16, "at 1rem", styled(nil, style.FontFamily(mono), style.FontSize(style.Rem(1)))),
		styled([]*dom.Node{
			styled([]*dom.Node{
				sized(24, "out of it at 150%", styled(nil, style.FontFamily("serif"))),
			}, style.FontSize(style.Percent(150))),
		}, style.FontFamily(mono)),
		sized(13, "a pre", dom.NewElement(dom.Pre)),
		styled([]*dom.Node{
			sized(12, "a pre under 12px", dom.NewElement(dom.Pre)),
		}, style.FontSize(style.Px(12))),
	)
	typed, warns := cascade.SheetOf("sizes", given...)
	require.Empty(t, warns)

	tr := cascade.NewTransitions()
	tr.BrowserSheets()
	tr.Compute(root, []*Sheet{typed})

	for n, size := range want {
		got := styleOf(n).Font.Size
		assert.InDelta(t, size, got, 0.001, "%s, as Chrome", names[n])
	}

	root.Walk(func(n *dom.Node) bool { dom.Data(n).Style = nil; return true })
	cascade.NewTransitions().Compute(root, []*Sheet{typed})

	assert.Equal(t, float32(16), styleOf(alone).Font.Size, "a game's monospace")
}
