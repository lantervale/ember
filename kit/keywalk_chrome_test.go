//go:build chrome

package kit_test

import (
	"bytes"
	"fmt"
	"maps"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/lantervale/ember"
	"github.com/lantervale/ember/css"
	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/html"
	"github.com/lantervale/ember/input"
	"github.com/lantervale/ember/internal/uichrome"
	"github.com/lantervale/ember/internal/usual"
	"github.com/lantervale/ember/kit"
	"github.com/lantervale/ember/platform"
	"github.com/lantervale/ember/ui"
	"github.com/lantervale/ember/ui/export"
	"github.com/lantervale/ember/world"
)

// TestTheKeysWorkEachControlAsInChrome gives each control the same keys in Chrome, in a page of
// ember and, where the kit has one like it, in the kit, and compares after every key what has
// the focus, the values, how far the page is scrolled and the events (ember#1964). What still
// differs is in stillDiffers, by its row of the issue: a repair takes its lines off.
func TestTheKeysWorkEachControlAsInChrome(t *testing.T) {
	chrome := openKeyed(t)
	differs := map[string]string{}
	for _, c := range keyedControls() {
		for _, keys := range c.keys {
			want := chrome.walk(c, keys)
			for who, build := range map[string]func() []*ui.Node{"page": c.page, "kit": c.kit} {
				if build == nil {
					continue
				}
				got := walkEmber(c, build(), who == "page", keys)
				if got != want {
					differs[fmt.Sprintf("%s, %s: %s", c.name, keys, who)] = "\nChrome\n" + want + "\nember\n" + got
				}
			}
		}
	}

	for _, step := range slices.Sorted(maps.Keys(differs)) {
		if _, known := stillDiffers[step]; !known {
			t.Errorf("%s differs from Chrome:%s", step, differs[step])
		}
	}
	for step, row := range stillDiffers {
		_, still := differs[step]
		assert.True(t, still, "%s is as Chrome's now: take it off stillDiffers (%s)", step, row)
	}
}

// keyedControl is a control among two buttons, before and after, the same in HTML and in the
// kit: keys are walks, each on a fresh page, the element start focused first.
type keyedControl struct {
	name      string
	page, kit func() []*ui.Node
	start     string
	keys      []string
}

// each are the keys a control is given one at a time.
var each = []string{ //nolint:gochecknoglobals // a test's table
	"Tab", "Shift+Tab", "ArrowDown", "ArrowUp", "ArrowLeft", "ArrowRight", "Home", "End",
	"PageUp", "PageDown", "Space", "Enter", "Escape", "b",
}

func keyedControls() []keyedControl {
	return slices.Concat(pressedControls(), chosenControls(), typedControls(), formControls(), tallControls())
}

// alone is a page of one control.
func alone(build func() *ui.Node) func() []*ui.Node {
	return func() []*ui.Node { return []*ui.Node{build()} }
}

func typed(kind string, args ...ui.Arg) *ui.Node {
	own := []ui.Arg{ui.Attr("type", kind), ui.ID("x")}

	return html.Input(append(own, args...)...)
}

func pressedControls() []keyedControl {
	return []keyedControl{
		{
			name:  "button",
			page:  alone(func() *ui.Node { return html.Button(ui.ID("x"), ui.Text("x")) }),
			kit:   alone(func() *ui.Node { return kit.Button("x", ui.ID("x")) }),
			start: "x",
			keys:  append(each, "Tab Shift+Tab"),
		},
		{
			name: "button before a disabled one",
			page: func() []*ui.Node {
				return []*ui.Node{html.Button(ui.ID("x")), html.Button(ui.Disabled()), html.Button(ui.ID("y"))}
			},
			kit: func() []*ui.Node {
				return []*ui.Node{kit.Button("", ui.ID("x")), kit.Button("", ui.Disabled()), kit.Button("", ui.ID("y"))}
			},
			start: "x",
			keys:  []string{"Tab", "Tab Shift+Tab"},
		},
		{
			name:  "link",
			page:  alone(func() *ui.Node { return html.A(ui.ID("x"), ui.Attr("href", "#q"), ui.Text("x")) }),
			start: "x",
			keys:  each,
		},
		{
			name: "details",
			page: alone(func() *ui.Node {
				return html.Details(ui.ID("d"), html.Summary(ui.ID("x"), ui.Text("x")), html.Button(ui.ID("in")))
			}),
			start: "x",
			keys:  append(each, "Space Tab", "Enter Enter"),
		},
	}
}

func chosenControls() []keyedControl {
	return []keyedControl{
		{
			name:  "checkbox",
			page:  alone(func() *ui.Node { return typed("checkbox") }),
			kit:   alone(func() *ui.Node { return kit.Check("x", ui.ID("x")) }),
			start: "x",
			keys:  append(each, "Space Space"),
		},
		{
			name:  "switch",
			page:  alone(func() *ui.Node { return typed("checkbox", ui.Attr("role", "switch")) }),
			kit:   alone(func() *ui.Node { return kit.Switch("x", ui.ID("x")) }),
			start: "x",
			keys:  each,
		},
		{
			name:  "radios, the second chosen",
			page:  radios(1),
			kit:   choice(1),
			start: "r1",
			keys:  append(each, "ArrowDown ArrowDown", "ArrowUp ArrowUp", "Tab Shift+Tab"),
		},
		{
			name:  "radios, none chosen",
			page:  radios(-1),
			kit:   choice(-1),
			start: "before",
			keys:  []string{"Tab", "Tab Tab", "Tab Space", "Tab ArrowDown", "Tab Enter"},
		},
		{
			name:  "range",
			page:  alone(func() *ui.Node { return typed("range", ui.Attr("value", "50")) }),
			kit:   alone(func() *ui.Node { return kit.Slider(50, ui.ID("x")) }),
			start: "x",
			keys:  each,
		},
		{
			name: "range of any step",
			page: alone(func() *ui.Node {
				return typed("range", ui.Attr("max", "1"), ui.Attr("step", "any"), ui.Attr("value", "0.5"))
			}),
			start: "x",
			keys:  []string{"ArrowLeft", "ArrowRight", "PageUp", "PageDown", "Home", "End"},
		},
		{
			name:  "range, right to left",
			page:  alone(func() *ui.Node { return typed("range", ui.Attr("value", "30"), ui.Attr("dir", "rtl")) }),
			start: "x",
			keys:  []string{"ArrowLeft", "ArrowRight", "Home", "End"},
		},
		{
			name:  "list box",
			page:  alone(func() *ui.Node { return animals(ui.ID("x"), ui.Attr("size", "3")) }),
			start: "x",
			keys:  append(each, "ArrowDown ArrowDown ArrowDown", "b b", "End Home"),
		},
	}
}

func typedControls() []keyedControl {
	area := func() *ui.Node { return html.Textarea(ui.ID("x"), ui.Text("one two")) }

	return []keyedControl{
		{
			name:  "text field",
			page:  alone(func() *ui.Node { return typed("text", ui.Attr("value", "one two")) }),
			kit:   alone(func() *ui.Node { return kit.TextInput("one two", ui.ID("x")) }),
			start: "before",
			keys:  []string{"Tab", "Tab b", "Tab Tab", "Tab Tab Shift+Tab", "Tab Enter", "Tab Escape"},
		},
		{
			name:  "text area",
			page:  alone(area),
			kit:   alone(func() *ui.Node { return kit.TextArea("one two", ui.ID("x")) }),
			start: "before",
			keys:  []string{"Tab", "Tab b", "Tab Tab", "Tab b Tab Shift+Tab", "Tab Escape"},
		},
		{
			name:  "number field",
			page:  alone(func() *ui.Node { return typed("number", ui.Attr("value", "5")) }),
			start: "before",
			keys:  []string{"Tab ArrowDown", "Tab ArrowUp", "Tab Escape", "Tab 1"},
		},
	}
}

// formControls stand in a form, before the button that submits it or before a text field alone.
func formControls() []keyedControl {
	field := func() []*ui.Node { return []*ui.Node{html.Input(ui.ID("beside"))} }
	button := func() []*ui.Node { return []*ui.Node{html.Button(ui.ID("send"), ui.Text("send"))} }
	var out []keyedControl
	for _, kind := range []string{"text", "checkbox", "radio", "range"} {
		inForm := func(more func() []*ui.Node) func() []*ui.Node {
			return alone(func() *ui.Node {
				form := html.Form(ui.ID("form"), typed(kind))
				form.Append(more()...)

				return form
			})
		}
		out = append(out,
			keyedControl{name: "form with a button, " + kind, page: inForm(button), start: "x", keys: []string{"Enter"}},
			keyedControl{name: "form of two fields, " + kind, page: inForm(field), start: "x", keys: []string{"Enter"}},
		)
	}

	return out
}

// tallControls stand at the top of a page 3,000 points tall.
func tallControls() []keyedControl {
	keys := []string{"ArrowDown", "ArrowDown ArrowUp", "ArrowRight", "Space", "PageDown", "End"}
	var out []keyedControl
	for name, build := range map[string]func() *ui.Node{
		"button":           func() *ui.Node { return html.Button(ui.ID("x")) },
		"link":             func() *ui.Node { return html.A(ui.ID("x"), ui.Attr("href", "#q"), ui.Text("x")) },
		"checkbox":         func() *ui.Node { return typed("checkbox") },
		"range":            func() *ui.Node { return typed("range") },
		"tabindex, a div":  func() *ui.Node { return html.Div(ui.ID("x"), ui.TabIndex(0), ui.Text("x")) },
		"summary":          func() *ui.Node { return html.Details(html.Summary(ui.ID("x"), ui.Text("x"))) },
		"empty text field": func() *ui.Node { return typed("text") },
	} {
		page := func() []*ui.Node { return []*ui.Node{build(), html.Div(css.Style("height: 3000px"))} }
		given := keys
		if name == "empty text field" {
			// the page keys in a field are the system's own, on macOS the page's
			given = []string{"ArrowDown", "ArrowDown ArrowUp", "ArrowRight"}
		}
		out = append(out, keyedControl{name: "tall page, " + name, page: page, start: "x", keys: given})
	}

	return out
}

func radios(chosen int) func() []*ui.Node {
	return func() []*ui.Node {
		var out []*ui.Node
		for i := range 4 {
			radio := typed("radio", ui.Attr("name", "g"), ui.ID(fmt.Sprintf("r%d", i)), ui.Checked(i == chosen))
			if i == 2 {
				ui.Disabled().Apply(radio)
			}
			out = append(out, radio)
		}

		return out
	}
}

func choice(chosen int) func() []*ui.Node {
	return alone(func() *ui.Node {
		var items []*ui.Node
		for i := range 4 {
			item := kit.ChoiceItem(kit.Label("x"), ui.ID(fmt.Sprintf("r%d", i)))
			if i == 2 {
				ui.Disabled().Apply(item)
			}
			items = append(items, item)
		}

		return kit.Choice(chosen, items)
	})
}

func animals(args ...ui.Arg) *ui.Node {
	list := html.Select(args...)
	for _, name := range []string{"ant", "bee", "boa", "cat", "bat", "dog"} {
		option := html.Option(ui.Text(name))
		if name == "boa" {
			ui.Disabled().Apply(option)
		}
		list.Append(option)
	}

	return list
}

// among puts nodes between the two buttons, in d.
func among(d *ui.Document, nodes []*ui.Node) {
	d.Body().Append(html.Button(ui.ID("before"), ui.Text("before")))
	d.Body().Append(nodes...)
	d.Body().Append(html.Button(ui.ID("after"), ui.Text("after")))
}

// keyedChrome is Chrome showing one page after another.
type keyedChrome struct {
	t    *testing.T
	url  string
	page []byte
	s    *uichrome.Session
}

func openKeyed(t *testing.T) *keyedChrome {
	t.Helper()
	k := &keyedChrome{t: t, page: []byte("<p>")}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		_, _ = w.Write(k.page)
	}))
	t.Cleanup(server.Close)
	k.url = server.URL
	k.s = uichrome.Open(t, k.url, geom.V2(640, 300), 1)

	return k
}

// walk gives c the keys and is what each did, one a line.
func (k *keyedChrome) walk(c keyedControl, keys string) string {
	k.t.Helper()
	d := usual.Document(ui.BrowserSheets(), css.CSS(keyedSheet))
	among(d, c.page())
	var page bytes.Buffer
	require.NoError(k.t, export.Write(&page, d))
	k.page = page.Bytes()
	k.s.Navigate(k.url)
	k.s.Eval(fmt.Sprintf(`
		window.events = {};
		for (const kind of ["input", "change", "click"]) document.addEventListener(kind, e => {
			if (kind === "click" && !e.target.matches("button, a, summary")) return;
			const heard = e.target.id + " " + kind;
			events[heard] = (events[heard] || 0) + 1;
		}, true);
		document.addEventListener("submit", e => {
			e.preventDefault();
			events["form submit"] = (events["form submit"] || 0) + 1;
		});
		document.getElementById(%q).focus();
		1`, c.start), nil)

	var out []string
	for key := range strings.FieldsSeq(keys) {
		name, shifted := strings.CutPrefix(key, "Shift+")
		mods := 0
		if shifted {
			mods = uichrome.Shift
		}
		switch name {
		case "Space":
			k.s.Key(" ", mods)
		case "Home", "End", "PageUp", "PageDown":
			k.s.PageKey(name)
		default:
			k.s.Key(name, mods)
		}
		var state string
		k.s.Eval(keyedState, &state)
		out = append(out, state)
	}

	return strings.Join(out, "\n")
}

const keyedSheet = "body { margin: 10px }"

// keyedState waits for the page to be still, then is its state, as keyedEmber.state.
const keyedState = `new Promise(done => {
	let last = -1, still = 0;
	const wait = () => {
		still = scrollY === last ? still + 1 : 0;
		last = scrollY;
		if (still < 12) return requestAnimationFrame(wait);
		const at = document.activeElement;
		const out = ["focus " + (at === document.body ? "-" : at.id)];
		if (scrollY > 0) out.push(scrollY > 2000 ? "at the end" : "scrolled");
		for (const n of document.querySelectorAll("[id]")) {
			if (n.checked) out.push(n.id + " on");
			if (n.localName === "details" && n.open) out.push(n.id + " open");
			if (n.localName === "select") out.push(n.id + " #" + n.selectedIndex);
			if (n.matches("textarea, input:not([type=checkbox], [type=radio])")) {
				let value = n.id + " " + JSON.stringify(n.value);
				if (n === at && n.matches("textarea, [type=text]")) value += " " + n.selectionStart + "-" + n.selectionEnd;
				out.push(value);
			}
		}
		done(out.concat(Object.keys(events).sort().map(e => e + " " + events[e])).join(", "));
	};
	wait();
})`

// keyedEmber is the same page in a window of ember.
type keyedEmber struct {
	doc    *ui.Document
	win    *platform.Window
	w      *world.World
	events map[string]int
}

// walkEmber is keyedChrome.walk in ember: nodes in a browser's page, or in a program.
func walkEmber(c keyedControl, nodes []*ui.Node, page bool, keys string) string {
	options := []ui.DocumentOption{kit.Theme(), css.CSS(keyedSheet)}
	if page {
		options = append(options, ui.BrowserSheets(), ui.ScrollingViewport(), ui.KeysFirst())
	}
	k := &keyedEmber{doc: usual.Document(append(options, ui.InstantScrolls())...), events: map[string]int{}}
	among(k.doc, nodes)
	k.win = platform.NewWindow(platform.Size(640, 300))
	k.win.Add(shownAs(k.doc, page))
	k.w = ember.New().AddEntities(k.win)
	k.win.Input().SetMouse(geom.V2(630, 290))
	k.w.RunFrames(3)
	k.doc.Body().Walk(func(n *ui.Node) bool {
		k.hear(n)
		if n.ID() == c.start {
			k.doc.Focus(n)
		}

		return true
	})
	k.w.RunFrames(3)

	var out []string
	for key := range strings.FieldsSeq(keys) {
		k.press(key)
		out = append(out, k.state())
	}

	return strings.Join(out, "\n")
}

// shownAs is what a window shows of doc: itself, or a page in the screen of a browser, a program's
// Document that frames it.
func shownAs(doc *ui.Document, page bool) *ui.Document {
	if !page {
		return doc
	}
	const fill = "body { margin: 0 } iframe { display: block; width: 640px; height: 300px; border: none }"
	screen := usual.Document(ui.InstantScrolls(), css.CSS(fill))
	frame := html.Iframe(doc, ui.Guarded())
	screen.Body().Append(frame)
	screen.Focus(frame)

	return screen
}

func (k *keyedEmber) hear(n *ui.Node) {
	if n.ID() == "" {
		return
	}
	for kind, event := range map[string]ui.EventType{"input": ui.EventInput, "change": ui.EventChange} {
		ui.On(n, event, func() { k.events[n.ID()+" "+kind]++ })
	}
	switch n.TagName() {
	case "form":
		ui.OnSubmit(func() { k.events["form submit"]++ }).Apply(n)
	case "button", "a", "summary", "kit-press":
		if _, item := n.Attr("aria-checked"); !item {
			ui.On(n, ui.EventClick, func() { k.events[n.ID()+" click"]++ })
		}
	}
}

var emberKeys = map[string]input.Key{ //nolint:gochecknoglobals // a test's table
	"Tab": input.KeyTab, "Enter": input.KeyEnter, "Escape": input.KeyEscape, "Space": input.KeySpace,
	"ArrowUp": input.KeyUp, "ArrowDown": input.KeyDown, "ArrowLeft": input.KeyLeft, "ArrowRight": input.KeyRight,
	"Home": input.KeyHome, "End": input.KeyEnd, "PageUp": input.KeyPageUp, "PageDown": input.KeyPageDown,
	"b": input.KeyB, "1": input.Key1,
}

func (k *keyedEmber) press(key string) {
	in := k.win.Input()
	name, shifted := strings.CutPrefix(key, "Shift+")
	in.SetKey(input.KeyLeftShift, shifted)
	in.SetKey(emberKeys[name], true)
	if name == "Space" {
		in.AddText(' ')
	}
	if len(name) == 1 {
		in.AddText(rune(name[0]))
	}
	k.w.RunFrames(1)
	in.SetKey(emberKeys[name], false)
	in.SetKey(input.KeyLeftShift, false)
	k.w.RunFrames(3)
}

func (k *keyedEmber) state() string {
	at := "-"
	if n := k.doc.FocusedElement(); n != nil {
		at = n.ID()
	}
	out := []string{"focus " + at}
	if y := k.doc.Scroll(k.doc.HTML()).Y; y > 2000 {
		out = append(out, "at the end")
	} else if y > 0 {
		out = append(out, "scrolled")
	}
	k.doc.Body().Walk(func(n *ui.Node) bool {
		if n.ID() != "" {
			out = append(out, k.stateOf(n, at)...)
		}

		return true
	})
	for _, heard := range slices.Sorted(maps.Keys(k.events)) {
		out = append(out, fmt.Sprintf("%s %d", heard, k.events[heard]))
	}

	return strings.Join(out, ", ")
}

func (k *keyedEmber) stateOf(n *ui.Node, focused string) []string {
	kind, _ := n.Attr("type")
	_, item := n.Attr("aria-checked")
	switch tag := n.TagName(); {
	case kind == "checkbox", kind == "radio", item, tag == "kit-tick":
		if k.doc.Checked(n) {
			return []string{n.ID() + " on"}
		}
	case tag == "details":
		if _, open := n.Attr("open"); open {
			return []string{n.ID() + " open"}
		}
	case tag == "select":
		return []string{fmt.Sprintf("%s #%d", n.ID(), k.doc.Selected(n))}
	case tag == "input", tag == "textarea", tag == "kit-line", tag == "kit-area", tag == "kit-range":
		value := fmt.Sprintf("%s %q", n.ID(), k.doc.Value(n))
		if n.ID() == focused && kind != "range" && kind != "number" && tag != "kit-range" {
			from, to := k.doc.SelectionRange(n)
			value += fmt.Sprintf(" %d-%d", from, to)
		}

		return []string{value}
	}

	return nil
}

// stillDiffers are the walks that do not end as Chrome's, by their row of ember#1964.
var stillDiffers = map[string]string{ //nolint:gochecknoglobals // a test's table
	"button, ArrowLeft: kit":                    "chosen: the arrows of a program move the focus",
	"button, ArrowRight: kit":                   "chosen: the arrows of a program move the focus",
	"checkbox, ArrowLeft: kit":                  "chosen: the arrows of a program move the focus",
	"checkbox, ArrowRight: kit":                 "chosen: the arrows of a program move the focus",
	"checkbox, Enter: kit":                      "C1",
	"list box, PageUp: page":                    "A9",
	"number field, Tab 1: page":                 "B1",
	"number field, Tab ArrowDown: page":         "A8",
	"number field, Tab ArrowUp: page":           "A8",
	"radios, none chosen, Tab Enter: kit":       "C1",
	"range of any step, ArrowLeft: page":        "A7",
	"range of any step, PageDown: page":         "A7",
	"range, ArrowDown: kit":                     "C2",
	"range, ArrowDown: page":                    "A5",
	"range, ArrowUp: kit":                       "C2",
	"range, ArrowUp: page":                      "A5",
	"range, right to left, ArrowLeft: page":     "A6",
	"range, right to left, ArrowRight: page":    "A6",
	"switch, ArrowLeft: kit":                    "chosen: the arrows of a program move the focus",
	"switch, ArrowRight: kit":                   "chosen: the arrows of a program move the focus",
	"switch, Enter: kit":                        "C1",
	"tall page, range, ArrowDown ArrowUp: page": "A5",
	"tall page, range, ArrowDown: page":         "A5",
	"text area, Tab Escape: kit":                "A10; chosen: Escape leaves a field of a program",
	"text area, Tab Escape: page":               "A10",
	"text area, Tab Tab: kit":                   "A10",
	"text area, Tab Tab: page":                  "A10",
	"text area, Tab b Tab Shift+Tab: kit":       "A10",
	"text area, Tab b Tab Shift+Tab: page":      "A10",
	"text area, Tab b: kit":                     "A10",
	"text area, Tab b: page":                    "A10",
	"text area, Tab: kit":                       "A10",
	"text area, Tab: page":                      "A10",
	"text field, Tab Enter: kit":                "B1",
	"text field, Tab Enter: page":               "B1",
	"text field, Tab Escape: kit":               "B1; chosen: Escape leaves a field of a program",
	"text field, Tab Escape: page":              "B1",
	"text field, Tab Tab Shift+Tab: kit":        "B1",
	"text field, Tab Tab Shift+Tab: page":       "B1",
	"text field, Tab Tab: kit":                  "B1",
	"text field, Tab Tab: page":                 "B1",
	"text field, Tab b: kit":                    "B1",
	"text field, Tab b: page":                   "B1",
	"text field, Tab: kit":                      "B1",
	"text field, Tab: page":                     "B1",
}
