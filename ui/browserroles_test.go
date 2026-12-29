package ui_test

import (
	"fmt"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/lantervale/ember/automation"
	"github.com/lantervale/ember/css"
	"github.com/lantervale/ember/html"
	"github.com/lantervale/ember/input"
	"github.com/lantervale/ember/internal/dom"
	"github.com/lantervale/ember/ui"
)

// roleCase is a widget told by its roles, and the part of it a person clicks.
type roleCase struct {
	name  string
	build func() (widget, clicked *ui.Node)
}

func withRole(role, text string, args ...ui.Arg) *ui.Node {
	n := html.Div(ui.Attr("role", role), ui.Text(text))
	for _, arg := range args {
		arg.Apply(n)
	}

	return n
}

func roleCases() []roleCase {
	return []roleCase{
		{"menubar, menuitem and menu", func() (*ui.Node, *ui.Node) {
			opener := withRole("menuitem", "File", withRole("menu", "", withRole("menuitem", "New")))

			return withRole("menubar", "", opener), opener
		}},
		{"a button's menu", func() (*ui.Node, *ui.Node) {
			opener := html.Button(
				ui.Attr("aria-haspopup", "menu"),
				ui.Attr("aria-controls", "more"),
				ui.Text("More"),
			)
			opened := withRole("menu", "", ui.ID("more"), withRole("menuitem", "Rename"))

			return html.Div(opener, opened), opener
		}},
		{"menuitemcheckbox", func() (*ui.Node, *ui.Node) {
			item := withRole("menuitemcheckbox", "Grid", ui.Attr("aria-checked", "false"))

			return withRole("menubar", "", item), item
		}},
		{"menuitemradio", func() (*ui.Node, *ui.Node) {
			first := withRole("menuitemradio", "Small", ui.Attr("aria-checked", "true"))
			second := withRole("menuitemradio", "Large", ui.Attr("aria-checked", "false"))

			return withRole("menubar", "", first, second), second
		}},
		{"tablist and tab", func() (*ui.Node, *ui.Node) {
			list, tabs, panels := tabbed()
			widget := html.Div(list)
			widget.Append(panels...)

			return widget, tabs[1]
		}},
		{"listbox and option", func() (*ui.Node, *ui.Node) {
			list, options := pictures()

			return list, options[1]
		}},
		{"grid and row", func() (*ui.Node, *ui.Node) {
			first := withRole("row", "", withRole("gridcell", "Alpha"))
			second := withRole("row", "", withRole("gridcell", "Beta"))

			return withRole("grid", "", first, second), second
		}},
		{"grid on a table", func() (*ui.Node, *ui.Node) {
			second := html.Tr(html.Td(ui.Text("Beta")))
			body := html.Tbody(html.Tr(html.Td(ui.Text("Alpha"))), second)

			return html.Table(ui.Attr("role", "grid"), body), second
		}},
		{"radiogroup and radio", func() (*ui.Node, *ui.Node) {
			first := withRole("radio", "Tiles", ui.TabIndex(0), ui.Attr("aria-checked", "true"))
			second := withRole("radio", "Objects", ui.TabIndex(-1), ui.Attr("aria-checked", "false"))

			return withRole("radiogroup", "", first, second), second
		}},
	}
}

// writtenOf is the elements of n with their attributes.
func writtenOf(n *ui.Node) string {
	var b strings.Builder
	dom.Walk(n, func(c *ui.Node) bool {
		if !c.IsText() {
			fmt.Fprintln(&b, c.TagName(), dom.OtherAttrs(c))
		}

		return true
	})

	return b.String()
}

// used clicks what the case says, then presses the keys widgets move by.
func used(l *live, clicked *ui.Node) {
	l.clickAt(clicked)
	for _, key := range []input.Key{input.KeyDown, input.KeyRight, input.KeyEnd, input.KeyEnter} {
		l.key(key)
	}
}

func TestARoleGivesABehaviourButInABrowsersPage(t *testing.T) {
	for _, c := range roleCases() {
		t.Run(c.name, func(t *testing.T) {
			widget, clicked := c.build()
			screen := liveDoc(t, widget)
			before := writtenOf(widget)
			used(screen, clicked)
			worked := before != writtenOf(widget) || len(screen.clicks) > 0
			assert.True(t, worked, "a screen's widget is worked by ui")

			widget, clicked = c.build()
			page := liveDocWith(t, []ui.DocumentOption{ui.BrowserSheets()}, widget)
			before = writtenOf(widget)
			used(page, clicked)
			assert.Equal(t, before, writtenOf(widget), "a page's is left to its scripts")
			assert.Empty(t, page.changes)
			assert.Empty(t, page.submits)
			if clicked.TagName() != "button" {
				assert.Empty(t, page.clicks)
			}
		})
	}
}

func TestAPagesMenuIsShown(t *testing.T) {
	list := withRole("menu", "", withRole("menuitem", "Open"))
	liveDocWith(t, []ui.DocumentOption{ui.BrowserSheets()}, list)
	assert.Positive(t, dom.BorderBoxOf(list).H, "nothing but the page's own rules hides it")

	list = withRole("menu", "", withRole("menuitem", "Open"))
	l := liveDoc(t, list)
	assert.Zero(t, l.doc.BorderBox(list).H, "a screen's waits to be opened")
	assert.Empty(t, l.roles(automation.RoleMenuItem))
}

func TestAPagesTooltipStaysWhereItsRulesPutIt(t *testing.T) {
	atTheEdge := css.Style("position: fixed; top: 0; right: -40px; width: 120px; height: 20px")
	for _, c := range []struct {
		name  string
		opts  []ui.DocumentOption
		moved bool
	}{
		{"screen", nil, true},
		{"page", []ui.DocumentOption{ui.BrowserSheets()}, false},
	} {
		t.Run(c.name, func(t *testing.T) {
			tip := withRole("tooltip", "Saves the file", atTheEdge)
			liveDocWith(t, c.opts, tip)

			_, side := tip.Attr("data-side")
			_, clamped := tip.Attr("data-clamp")
			assert.Equal(t, c.moved, side || clamped)
		})
	}
}

func TestAPagesTabsAreEachATabStop(t *testing.T) {
	list, tabs, _ := tabbed()
	l := liveDocWith(t, []ui.DocumentOption{ui.BrowserSheets()}, list)

	l.doc.Focus(tabs[0])
	l.frames(1)
	l.key(input.KeyTab)
	assert.True(t, l.doc.Focused(tabs[1]), "a button is one whatever its role")
}

func TestAutomationSaysAPagesRoles(t *testing.T) {
	type said struct {
		role, label string
		value       any
		enabled     bool
	}
	saidBy := func(l *live) []said {
		var out []said
		_, all := l.auto.Snapshot("", "")
		for _, e := range all {
			if e.Role != automation.RoleLabel {
				out = append(out, said{e.Role, e.Label, e.Value, e.Enabled})
			}
		}

		return out
	}

	for _, c := range roleCases() {
		if strings.Contains(c.name, "menu") && !strings.HasPrefix(c.name, "menuitem") {
			continue
		}
		t.Run(c.name, func(t *testing.T) {
			widget, _ := c.build()
			screen := saidBy(liveDoc(t, widget))
			require.NotEmpty(t, screen)

			widget, _ = c.build()
			page := saidBy(liveDocWith(t, []ui.DocumentOption{ui.BrowserSheets()}, widget))
			assert.Equal(t, screen, page)
		})
	}

	list := withRole("menu", "", withRole("menuitem", "Open"), withRole("menuitem", "Close"))
	page := liveDocWith(t, []ui.DocumentOption{ui.BrowserSheets()}, list)
	assert.Equal(t, []string{"Open", "Close"}, page.roles(automation.RoleMenuItem), "those of a menu shown")
}

func TestAPagesControlsKeepWhatTheirElementDoes(t *testing.T) {
	box := html.Input(ui.Type("radio"), ui.Attr("role", "radio"), ui.Attr("name", "size"))
	heard := 0
	button := html.Button(ui.Attr("role", "menuitem"), ui.Text("Save"), ui.OnClick(func() { heard++ }))
	l := liveDocWith(t, []ui.DocumentOption{ui.BrowserSheets()}, box, button)

	l.clickAt(box)
	assert.True(t, l.doc.Checked(box))

	l.clickAt(button)
	l.key(input.KeyEnter)
	assert.Equal(t, 2, heard)
}
