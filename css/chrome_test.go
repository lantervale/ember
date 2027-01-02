//go:build chrome

package css_test

import (
	"encoding/json"
	"fmt"
	"math"
	"net/url"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/lantervale/ember/color"
	"github.com/lantervale/ember/css"
	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/html"
	"github.com/lantervale/ember/internal/computed"
	"github.com/lantervale/ember/internal/dom"
	"github.com/lantervale/ember/internal/uichrome"
	"github.com/lantervale/ember/internal/usual"
	"github.com/lantervale/ember/ui"
)

// compared lists the properties checked against Chrome, each with how to
// write ours as getComputedStyle does.
//
//nolint:gochecknoglobals // the properties compared, a test table
var compared = map[string]func(s *computed.Computed) string{
	"color":              func(s *computed.Computed) string { return rgb(s.Color) },
	"background-color":   func(s *computed.Computed) string { return rgb(s.Background) },
	"border-top-color":   func(s *computed.Computed) string { return rgb(s.BorderColor.Top) },
	"border-left-color":  func(s *computed.Computed) string { return rgb(s.BorderColor.Left) },
	"border-top-width":   func(s *computed.Computed) string { return px(s.Border.Top) },
	"border-right-width": func(s *computed.Computed) string { return px(s.Border.Right) },
	"border-bottom-style": func(s *computed.Computed) string {
		return []string{"none", "solid", "dashed", "dotted", "inset", "outset"}[s.BorderStyle.Bottom]
	},
	"font-size":   func(s *computed.Computed) string { return px(s.Font.Size) },
	"font-weight": func(s *computed.Computed) string { return num(s.Font.Weight) },
	"font-style": func(s *computed.Computed) string {
		return map[bool]string{true: "italic", false: "normal"}[s.Font.Italic]
	},
	"font-family":  func(s *computed.Computed) string { return strings.Join(s.Font.Family, ", ") },
	"font-stretch": func(s *computed.Computed) string { return num(s.Font.Stretch) + "%" },
	"font-palette": func(s *computed.Computed) string {
		if s.Font.Palette == "" {
			return "normal"
		}
		return s.Font.Palette
	},
	"font-variation-settings": func(s *computed.Computed) string {
		if len(s.Font.Variations) == 0 {
			return "normal"
		}
		parts := make([]string, len(s.Font.Variations))
		for i, v := range s.Font.Variations {
			parts[i] = fmt.Sprintf("%q %s", v.Tag, num(v.Value))
		}
		return strings.Join(parts, ", ")
	},
	"text-decoration-skip-ink": func(s *computed.Computed) string {
		return [...]string{"auto", "none", "all"}[s.SkipInk]
	},
	"tab-size": func(s *computed.Computed) string {
		if s.TabSize.Length {
			return px(s.TabSize.Px)
		}
		return num(s.TabSize.Spaces)
	},
	"word-break": func(s *computed.Computed) string {
		return [...]string{"normal", "break-all", "keep-all", "break-word"}[s.WordBreak]
	},
	"line-break": func(s *computed.Computed) string {
		return [...]string{"auto", "loose", "normal", "strict", "anywhere"}[s.LineBreak]
	},
	"font-variant-caps": func(s *computed.Computed) string {
		return [...]string{"normal", "small-caps", "all-small-caps", "petite-caps", "all-petite-caps", "unicase",
			"titling-caps"}[s.Font.Caps]
	},
	"font-variant-emoji": func(s *computed.Computed) string {
		return [...]string{"normal", "text", "emoji", "unicode"}[s.Font.Emoji]
	},
	"font-variant-ligatures":  func(s *computed.Computed) string { return orNormal(s.FontVariant.Ligatures) },
	"font-variant-numeric":    func(s *computed.Computed) string { return orNormal(s.FontVariant.Numeric) },
	"font-variant-east-asian": func(s *computed.Computed) string { return orNormal(s.FontVariant.EastAsian) },
	"font-variant-alternates": func(s *computed.Computed) string { return orNormal(s.FontVariant.Alternates) },
	"font-variant-position":   func(s *computed.Computed) string { return orNormal(s.FontVariant.Position) },
	"font-feature-settings":   func(s *computed.Computed) string { return orNormal(s.FeatureSettings) },
	"font-kerning": func(s *computed.Computed) string {
		return [...]string{"auto", "normal", "none"}[s.Kerning]
	},
	"line-height": func(s *computed.Computed) string {
		switch {
		case s.LineHeight.Normal:
			return "normal"
		case s.LineHeight.Factor != 0:
			return px(s.LineHeight.Factor * s.Font.Size)
		}
		return px(s.LineHeight.Px)
	},
	"letter-spacing": func(s *computed.Computed) string {
		if l := s.LetterSpacing; l.Percent != 0 && l.Px == 0 {
			return num(l.Percent) + "%"
		}
		if s.LetterSpacing.Px == 0 {
			return "normal"
		}
		return px(s.LetterSpacing.Px)
	},
	"word-spacing": func(s *computed.Computed) string {
		if w := s.WordSpacing; w.Percent != 0 && w.Px == 0 {
			return num(w.Percent) + "%"
		}
		return px(s.WordSpacing.Px)
	},
	"display": func(s *computed.Computed) string {
		if s.ListItem {
			return "list-item"
		}
		return []string{"inline", "block", "inline-block", "flex", "inline-flex", "grid", "inline-grid", "none",
			"contents"}[s.Display]
	},
	"position": func(s *computed.Computed) string {
		return []string{"static", "relative", "absolute", "fixed", "sticky"}[s.Position]
	},
	"padding-top":  func(s *computed.Computed) string { return length(s.Padding.Top) },
	"padding-left": func(s *computed.Computed) string { return length(s.Padding.Left) },
	"margin-top":   func(s *computed.Computed) string { return length(s.Margin.Top) },
	"margin-right": func(s *computed.Computed) string { return length(s.Margin.Right) },
	"opacity":      func(s *computed.Computed) string { return num(s.Opacity) },
	"text-align": func(s *computed.Computed) string {
		return []string{"start", "end", "left", "right", "center", "justify", "-webkit-left", "-webkit-right",
			"-webkit-center"}[s.TextAlign]
	},
	"text-transform": func(s *computed.Computed) string {
		return s.TextTransform.String()
	},
	"white-space": func(s *computed.Computed) string {
		return []string{"normal", "nowrap", "pre", "pre-wrap", "pre-line", "preserve-breaks nowrap", "break-spaces",
			"break-spaces nowrap"}[s.WhiteSpace]
	},
	"white-space-collapse": func(s *computed.Computed) string {
		return []string{"collapse", "preserve", "preserve-breaks", "break-spaces"}[s.WhiteSpace.Collapse()]
	},
	"text-wrap-mode": wrapMode,
	"text-wrap-style": func(s *computed.Computed) string {
		return []string{"auto", "balance", "pretty", "stable"}[s.WrapStyle]
	},
	"text-wrap": func(s *computed.Computed) string {
		if s.WrapStyle == computed.WrapAuto {
			return wrapMode(s)
		}
		return strings.TrimPrefix(wrapMode(s)+" ", "wrap ") + []string{"auto", "balance", "pretty", "stable"}[s.WrapStyle]
	},
	"hyphens": func(s *computed.Computed) string { return []string{"manual", "none", "auto"}[s.Hyphens] },
	"hyphenate-character": func(s *computed.Computed) string {
		if !s.HyphenChosen {
			return "auto"
		}
		return strconv.Quote(s.HyphenChar)
	},
	"text-box-trim": boxTrim,
	"text-box-edge": boxEdge,
	"text-box": func(s *computed.Computed) string {
		switch {
		case s.TextBoxTrim == computed.TrimNone && !s.TextBoxEdge.Named:
			return "normal"
		case !s.TextBoxEdge.Named:
			return boxTrim(s)
		case s.TextBoxTrim == computed.TrimBoth:
			return boxEdge(s)
		}
		return boxTrim(s) + " " + boxEdge(s)
	},
	"text-spacing-trim": func(s *computed.Computed) string {
		return []string{"normal", "space-all", "space-first", "trim-start"}[s.SpacingTrim]
	},
	"text-autospace": func(s *computed.Computed) string {
		return map[bool]string{true: "normal", false: "no-autospace"}[s.Autospace]
	},
	"interpolate-size": func(s *computed.Computed) string {
		return map[bool]string{true: "allow-keywords", false: "numeric-only"}[s.KeywordSizes]
	},
	"overflow-x": func(s *computed.Computed) string { return overflow(s.Overflow.Width) },
	"overflow-y": func(s *computed.Computed) string { return overflow(s.Overflow.Height) },
	"z-index": func(s *computed.Computed) string {
		return map[bool]string{true: "auto", false: strconv.Itoa(s.ZIndex)}[s.ZAuto]
	},
	"flex-grow":   func(s *computed.Computed) string { return num(s.Grow) },
	"flex-shrink": func(s *computed.Computed) string { return num(s.Shrink) },
	"order":       func(s *computed.Computed) string { return strconv.Itoa(s.Order) },
	"visibility": func(s *computed.Computed) string {
		if s.Collapse {
			return "collapse"
		}
		return map[bool]string{true: "visible", false: "hidden"}[s.Visible]
	},
	"empty-cells": func(s *computed.Computed) string {
		return map[bool]string{true: "hide", false: "show"}[s.EmptyCellsHide]
	},
	"column-span": func(s *computed.Computed) string {
		return map[bool]string{true: "all", false: "none"}[s.ColumnSpanAll]
	},
	"pointer-events": func(s *computed.Computed) string {
		return map[bool]string{true: "none", false: "auto"}[s.PointerNone]
	},
	"text-overflow": func(s *computed.Computed) string {
		return map[bool]string{true: "ellipsis", false: "clip"}[s.Ellipsis]
	},
	"column-gap": func(s *computed.Computed) string {
		if s.Gap.Width.Kind == computed.Auto {
			return "normal"
		}
		return length(s.Gap.Width)
	},
	"outline-width":  func(s *computed.Computed) string { return px(s.OutlineWidth) },
	"outline-offset": func(s *computed.Computed) string { return px(s.OutlineOffset) },
}

func rgb(c color.Color) string {
	s := c.SRGB()
	ch := func(v float32) int { return int(math.Round(float64(v) * 255)) }
	if c.A >= 1 {
		return fmt.Sprintf("rgb(%d, %d, %d)", ch(s[0]), ch(s[1]), ch(s[2]))
	}
	return fmt.Sprintf("rgba(%d, %d, %d, %s)", ch(s[0]), ch(s[1]), ch(s[2]), num(c.A))
}

func px(v float32) string { return num(v) + "px" }

func num(v float32) string { return strconv.FormatFloat(float64(v), 'f', -1, 32) }

func length(l computed.Length) string {
	if l.Kind == computed.Auto {
		return "auto"
	}
	return px(l.Px)
}

func overflow(o computed.Overflow) string {
	return []string{"visible", "hidden", "clip", "scroll", "auto"}[o]
}

//nolint:gochecknoglobals // a fixed table
var flowNames = strings.NewReplacer("flow-start", "flex-start", "flow-end", "flex-end")

// same compares two computed values: numbers within 0.01 wherever they
// stand, colours channel by channel within one step.
func same(prop, ours, chrome string) bool {
	norm := func(s string) string { return strings.ReplaceAll(s, `"`, "") }
	ours, chrome = norm(ours), norm(pageURL.ReplaceAllStringFunc(oklchToRGB(chrome), func(m string) string {
		p, _ := url.PathUnescape(pageURL.FindStringSubmatch(m)[1])
		return "url(" + p + ")"
	}))
	if strings.HasPrefix(prop, "align-") || strings.HasPrefix(prop, "justify-") {
		// Chrome 158 writes flex-start and flex-end as flow-start and flow-end.
		chrome = flowNames.Replace(chrome)
	}
	if ours == chrome {
		return true
	}
	switch {
	case (prop == "min-width" || prop == "min-height") && ours == "auto" && chrome == "0px":
		// Chrome reports min-*: auto as 0px on a box that is no flex or
		// grid item, and on no box at all.
		return true
	case prop == "transition-property" && ours == "all" && chrome == "none":
		// none and the initial all 0s both mean no transition: Transitions
		// is empty for both.
		return true
	case prop == "aspect-ratio" && strings.Contains(chrome, " / "):
		var w, h float64
		if _, err := fmt.Sscanf(chrome, "%g / %g", &w, &h); err != nil {
			return false
		}
		r, err := strconv.ParseFloat(ours, 64)
		return err == nil && h != 0 && math.Abs(r-w/h) < 1e-4
	}
	if sameNumbers(ours, chrome) {
		return true
	}
	ca, cb := channels(ours), channels(chrome)
	if ca != nil && len(ca) == len(cb) {
		for i := range ca {
			tol := 1.0
			if i == 3 {
				tol = 0.01
			}
			if math.Abs(ca[i]-cb[i]) > tol {
				return false
			}
		}
		return true
	}
	return false
}

func channels(s string) []float64 {
	s = strings.TrimPrefix(strings.TrimPrefix(s, "rgba("), "rgb(")
	if !strings.HasSuffix(s, ")") {
		return nil
	}
	var out []float64
	for _, p := range strings.Split(strings.TrimSuffix(s, ")"), ",") {
		v, err := strconv.ParseFloat(strings.TrimSpace(p), 64)
		if err != nil {
			return nil
		}
		out = append(out, v)
	}
	return out
}

func wrapMode(s *computed.Computed) string {
	return map[bool]string{true: "wrap", false: "nowrap"}[s.WhiteSpace.Wraps()]
}

func boxTrim(s *computed.Computed) string {
	return []string{"none", "trim-start", "trim-end", "trim-both"}[s.TextBoxTrim]
}

func boxEdge(s *computed.Computed) string {
	e := s.TextBoxEdge
	if !e.Named {
		return "auto"
	}
	over := []string{"text", "cap", "ex", "alphabetic"}[e.Over]
	if e.Over == computed.EdgeText && e.Under == computed.EdgeText {
		return over
	}
	return over + " " + []string{"text", "cap", "ex", "alphabetic"}[e.Under]
}

func matchChrome(t *testing.T, d *ui.Document) {
	t.Helper()
	matchChromeProps(t, d, compared, 0)
}

// matchChromeProps compares props on every element from the skip-th on.
func matchChromeProps(t *testing.T, d *ui.Document, props map[string]func(*computed.Computed) string, skip int) {
	t.Helper()
	d.Layout(geom.V2(800, 600))
	matchChromeShown(t, d, props, skip, "", nil, func(n *dom.Node) *computed.Computed { return dom.Data(n).Style })
}

// holdAtStart begins a script that moves a page in Chrome: it pauses at
// their start the transitions and animations the page began as it
// loaded, which ui begins at time 0, so the time Chrome took to reach
// the script, a frame or more on a loaded machine, moves none of them.
const holdAtStart = `document.getAnimations().forEach(a => { a.pause(); a.currentTime = 0; });
`

// matchChromeShown compares what read gives with Chrome's computed styles
// after script ran in the page; then, if set, does on ui's side what
// script did in Chrome's.
func matchChromeShown(t *testing.T, d *ui.Document, props map[string]func(*computed.Computed) string, skip int,
	script string, then func(), read func(*dom.Node) *computed.Computed) {
	t.Helper()
	matchChromeScaled(t, d, 1, props, skip, script, then, read)
}

// matchChromeScaled is matchChromeShown on a display of scale device
// pixels per point.
func matchChromeScaled(t *testing.T, d *ui.Document, scale float32, props map[string]func(*computed.Computed) string,
	skip int, script string, then func(), read func(*dom.Node) *computed.Computed) {
	t.Helper()
	names := sortedNames(props)
	want, err := uichrome.StylesAfterScaled(d, geom.V2(800, 600), scale, names, script)
	if err != nil {
		t.Fatal(err)
	}
	compareShown(t, d, props, names, want, skip, then, read)
}

// matchChromeFocused is matchChromeShown for a script that gives an element the
// focus, which Chrome's page has only when driven (chrome.StylesFocused).
func matchChromeFocused(t *testing.T, d *ui.Document, props map[string]func(*computed.Computed) string, skip int,
	script string, then func(), read func(*dom.Node) *computed.Computed) {
	t.Helper()
	names := sortedNames(props)
	want := uichrome.StylesFocused(t, d, geom.V2(800, 600), names, script)
	compareShown(t, d, props, names, want, skip, then, read)
}

func sortedNames(props map[string]func(*computed.Computed) string) []string {
	names := make([]string, 0, len(props))
	for p := range props {
		names = append(names, p)
	}
	slices.Sort(names)

	return names
}

// compareShown runs then, if set, which does on ui's side what the script did in
// Chrome's, then compares what read gives for each element after the first skip
// with want, Chrome's values of names.
func compareShown(t *testing.T, d *ui.Document, props map[string]func(*computed.Computed) string, names []string,
	want []map[string]string, skip int, then func(), read func(*dom.Node) *computed.Computed) {
	t.Helper()
	if then != nil {
		then()
	}
	for _, w := range d.Warnings() {
		t.Errorf("warning: %v", w)
	}
	var got []*dom.Node
	dom.Walk(d.HTML(), func(n *dom.Node) bool {
		if !n.IsText() {
			got = append(got, n)
		}
		return true
	})
	if len(got) != len(want) {
		t.Fatalf("ember has %d elements, Chrome %d", len(got), len(want))
	}
	checked := 0
	for i, n := range got[skip:] {
		i += skip
		s := read(n)
		if s == nil {
			s = css.StyleOn(d, n)
		}
		for _, p := range names {
			ours := props[p](s)
			if !same(p, ours, want[i][p]) {
				t.Errorf("%s %s: ember %q, Chrome %q", where(n), p, ours, want[i][p])
			}
			checked++
		}
	}
	t.Logf("%d elements, %d values compared", len(got), checked)
}

func where(n *dom.Node) string {
	s := dom.TagOf(n).String()
	if n.ID() != "" {
		s += "#" + n.ID()
	}
	return s
}

func TestCascadeMatchesChrome(t *testing.T) {
	fsys := fstest.MapFS{"cascade.css": {Data: []byte(`
:root { --ink: #f7efdd; --pad: 6px; --gap: calc(var(--pad) * 2); }
body { color: var(--ink); font-size: 14px; line-height: 1.5; letter-spacing: 0.05em; word-spacing: 0.25em; }
#spec { color: #00f; }
div.card { color: #0f0; padding: 4px; }
.card.hot { color: #f00; background-color: rgb(10 20 30 / 50%); }
.card { opacity: 0.25; }
.hot { opacity: 0.75; }
div { border-top: 3px solid; }
#imp { margin-top: 5px !important; }
#imp.card { margin-top: 9px; }
.card > p:first-child { font-weight: bold; font-style: italic; }
.card > p:last-child { font-weight: lighter; text-align: center; }
p:not(:first-child, :last-child) { white-space: nowrap; text-overflow: ellipsis; overflow-x: hidden; }
span { font-size: 1.5em; padding-left: 1rem; border-left-color: currentcolor; }
.reset { color: initial; font-size: unset; padding-top: inherit; letter-spacing: normal; word-spacing: normal; }
.flex { display: flex; column-gap: var(--gap); }
.flex > span { flex: 2 0 10px; order: 3; }
.abs { position: absolute; z-index: 4; pointer-events: none; word-spacing: -2px; }
.flex { word-spacing: 50%; letter-spacing: 10%; }
.vars {
  --pad: 11px; padding-top: var(--pad); margin-right: var(--missing, 7px);
  outline: 2px solid var(--ink); outline-offset: 1px;
}
.cycle { --a: var(--b); --b: var(--a); color: var(--a, #123456); }
.hidden { visibility: hidden; }
.folded { visibility: collapse; empty-cells: hide; column-span: all; }
input[type="checkbox"] { background-color: tomato; }
input[type=range][title] { background-color: RebeccaPurple; border-top: 2px solid currentColor; color: darkslategray; }
[title="tip"] { outline-color: currentColor; outline-style: dotted; }
[hidden-ish] { opacity: 0.6; }
`)}}
	d := usual.Document(css.Stylesheet(fsys, "cascade.css"))
	d.Body().Append(
		html.Div(ui.ID("spec"), ui.Class("card", "hot"), ui.Text("id beats classes")),
		html.Div(ui.Class("card", "hot"), ui.ID("imp"), css.Style("color: #abc; opacity: 0.5"),
			html.P(ui.Text("first")),
			html.P(ui.Text("middle"), html.Span(ui.Class("reset"), ui.Text("reset"))),
			html.P(ui.Text("last")),
		),
		html.Div(ui.Class("flex"),
			html.Span(ui.Text("item")),
			html.Span(ui.Class("abs"), ui.Text("abs")),
			html.Button(ui.Text("button inherits")),
		),
		html.Div(ui.Class("vars", "cycle"), html.Span(ui.Class("hidden"), ui.Text("vars"))),
		html.Div(ui.Class("folded"), html.Span(ui.Text("inherits collapse and hide, not the span"))),
		html.Div(
			css.Style("font-size: 20px; --ink: #0ff"),
			html.P(css.Style("color: var(--ink)"), ui.Text("inline var")),
		),
		html.Div(
			html.Input(ui.Type("checkbox")),
			html.Input(ui.Type("range"), ui.Attr("title", "tip")),
			html.Input(ui.Type("range"), ui.Attr("hidden-ish", "")),
		),
	)
	matchChrome(t, d)
}

func orNormal(s string) string {
	if s == "" {
		return "normal"
	}
	return s
}

func lengthCSS(l computed.Length) string {
	switch l.Kind {
	case computed.Auto:
		return "auto"
	case computed.MinContent:
		return "min-content"
	case computed.MaxContent:
		return "max-content"
	case computed.None:
		return "none"
	case computed.Stretch:
		return "stretch"
	case computed.Fr:
		return num(l.Px) + "fr"
	case computed.FitContent:
		if l.Px == 0 && l.Percent == 0 {
			return "fit-content"
		}
		arg := computed.Length{Kind: computed.Fixed, Px: l.Px, Percent: l.Percent, IsPercent: l.IsPercent}
		return "fit-content(" + lengthCSS(arg) + ")"
	case computed.Fixed:
		// a length or percentage, as below
	}
	switch {
	case !l.IsPercent:
		return px(l.Px)
	case l.Px == 0:
		return num(l.Percent) + "%"
	case l.Px < 0:
		return "calc(" + num(l.Percent) + "% - " + px(-l.Px) + ")"
	}
	return "calc(" + num(l.Percent) + "% + " + px(l.Px) + ")"
}

func trackCSS(t computed.Track) string {
	if t.Min == t.Max {
		return lengthCSS(t.Min)
	}
	return "minmax(" + lengthCSS(t.Min) + ", " + lengthCSS(t.Max) + ")"
}

func tracksCSS(rs []computed.TrackRepeat, subgrid bool) string {
	if subgrid {
		parts := []string{"subgrid"}
		for _, r := range rs {
			var names []string
			for _, n := range r.Names {
				names = append(names, "["+strings.Join(n, " ")+"]")
			}
			switch r.Count {
			case 1:
				parts = append(parts, names...)
			case computed.AutoFill:
				parts = append(parts, "repeat(auto-fill, "+strings.Join(names, " ")+")")
			default:
				parts = append(parts, "repeat("+strconv.Itoa(r.Count)+", "+strings.Join(names, " ")+")")
			}
		}
		return strings.Join(parts, " ")
	}
	if len(rs) == 0 {
		return "none"
	}
	var parts []string
	for _, r := range rs {
		var ts []string
		for _, t := range r.Tracks {
			ts = append(ts, trackCSS(t))
		}
		switch r.Count {
		case 1:
			parts = append(parts, ts...)
		case computed.AutoFill:
			parts = append(parts, "repeat(auto-fill, "+strings.Join(ts, " ")+")")
		case computed.AutoFit:
			parts = append(parts, "repeat(auto-fit, "+strings.Join(ts, " ")+")")
		default:
			parts = append(parts, "repeat("+strconv.Itoa(r.Count)+", "+strings.Join(ts, " ")+")")
		}
	}
	return strings.Join(parts, " ")
}

func autoTracksCSS(ts []computed.Track) string {
	var parts []string
	for _, t := range ts {
		parts = append(parts, trackCSS(t))
	}
	if len(parts) == 0 {
		return "auto"
	}
	return strings.Join(parts, " ")
}

func lineCSS(g computed.GridLine) string {
	switch {
	case g.Span > 0:
		return "span " + strconv.Itoa(g.Span)
	case g.Line != 0:
		return strconv.Itoa(g.Line)
	}
	return "auto"
}

func alignName(a computed.Align) string {
	return [...]string{"normal", "auto", "stretch", "start", "end", "flex-start", "flex-end", "center", "baseline",
		"space-between", "space-around", "space-evenly"}[a]
}

func cornerCSS(c computed.Size[computed.Length]) string { return lengthCSS(c.Width) }

func shadowsCSS(ss []computed.Shadow) string {
	if len(ss) == 0 {
		return "none"
	}
	var parts []string
	for _, s := range ss {
		p := fmt.Sprintf("%s %s %s %s %s", rgb(s.Color), px(s.X), px(s.Y), px(s.Blur), px(s.Spread))
		if s.Inset {
			p += " inset"
		}
		parts = append(parts, p)
	}
	return strings.Join(parts, ", ")
}

func transitionsCSS(ts []computed.Transition, f func(computed.Transition) string) string {
	if len(ts) == 0 {
		ts = []computed.Transition{{Property: "all"}}
	}
	var parts []string
	for _, t := range ts {
		parts = append(parts, f(t))
	}
	return strings.Join(parts, ", ")
}

func seconds(v float32) string { return num(v) + "s" }

// everything is every property css computes, as Chrome writes its
// computed value on an element with no box (inside display: none).
//
//nolint:gochecknoglobals // every property, a test table
var everything = func() map[string]func(s *computed.Computed) string {
	m := map[string]func(s *computed.Computed) string{
		"box-sizing":   func(s *computed.Computed) string { return []string{"border-box", "content-box"}[s.BoxSizing] },
		"width":        func(s *computed.Computed) string { return lengthCSS(s.Size.Width) },
		"height":       func(s *computed.Computed) string { return lengthCSS(s.Size.Height) },
		"min-width":    func(s *computed.Computed) string { return lengthCSS(s.MinSize.Width) },
		"min-height":   func(s *computed.Computed) string { return lengthCSS(s.MinSize.Height) },
		"max-width":    func(s *computed.Computed) string { return lengthCSS(s.MaxSize.Width) },
		"max-height":   func(s *computed.Computed) string { return lengthCSS(s.MaxSize.Height) },
		"top":          func(s *computed.Computed) string { return lengthCSS(s.Inset.Top) },
		"right":        func(s *computed.Computed) string { return lengthCSS(s.Inset.Right) },
		"bottom":       func(s *computed.Computed) string { return lengthCSS(s.Inset.Bottom) },
		"left":         func(s *computed.Computed) string { return lengthCSS(s.Inset.Left) },
		"aspect-ratio": func(s *computed.Computed) string { return aspect(s.AspectRatio) },
		"flex-direction": func(s *computed.Computed) string {
			return []string{"row", "row-reverse", "column", "column-reverse"}[s.Direction]
		},
		"flex-wrap": func(s *computed.Computed) string {
			return []string{"nowrap", "wrap",
				"wrap-reverse"}[s.Wrap]
		},
		"flex-basis":            func(s *computed.Computed) string { return lengthCSS(s.Basis) },
		"row-gap":               func(s *computed.Computed) string { return gapCSS(s.Gap.Height) },
		"align-items":           func(s *computed.Computed) string { return alignName(s.AlignItems) },
		"align-self":            func(s *computed.Computed) string { return alignName(s.AlignSelf) },
		"align-content":         func(s *computed.Computed) string { return alignName(s.AlignContent) },
		"justify-content":       func(s *computed.Computed) string { return alignName(s.JustifyContent) },
		"justify-items":         func(s *computed.Computed) string { return alignName(s.JustifyItems) },
		"justify-self":          func(s *computed.Computed) string { return alignName(s.JustifySelf) },
		"grid-template-columns": func(s *computed.Computed) string { return tracksCSS(s.Columns, s.Subgrid.Width) },
		"grid-template-rows":    func(s *computed.Computed) string { return tracksCSS(s.Rows, s.Subgrid.Height) },
		"grid-auto-columns":     func(s *computed.Computed) string { return autoTracksCSS(s.AutoColumns) },
		"grid-auto-rows":        func(s *computed.Computed) string { return autoTracksCSS(s.AutoRows) },
		"grid-auto-flow": func(s *computed.Computed) string {
			return []string{"row", "column", "dense", "column dense"}[s.Flow]
		},
		"grid-column-start": func(s *computed.Computed) string { return lineCSS(s.Column[0]) },
		"grid-column-end":   func(s *computed.Computed) string { return lineCSS(s.Column[1]) },
		"grid-row-start":    func(s *computed.Computed) string { return lineCSS(s.Row[0]) },
		"grid-row-end":      func(s *computed.Computed) string { return lineCSS(s.Row[1]) },
		"overflow-wrap": func(s *computed.Computed) string {
			return map[bool]string{true: "break-word", false: "normal"}[s.BreakWord]
		},
		"background-image":           func(s *computed.Computed) string { return image(s.BackgroundLayer(0).Image.Source) },
		"border-right-color":         func(s *computed.Computed) string { return rgb(s.BorderColor.Right) },
		"border-bottom-color":        func(s *computed.Computed) string { return rgb(s.BorderColor.Bottom) },
		"border-bottom-width":        func(s *computed.Computed) string { return px(s.Border.Bottom) },
		"border-left-width":          func(s *computed.Computed) string { return px(s.Border.Left) },
		"border-top-style":           func(s *computed.Computed) string { return borderStyle(s.BorderStyle.Top) },
		"border-right-style":         func(s *computed.Computed) string { return borderStyle(s.BorderStyle.Right) },
		"border-left-style":          func(s *computed.Computed) string { return borderStyle(s.BorderStyle.Left) },
		"border-top-left-radius":     func(s *computed.Computed) string { return cornerCSS(s.Radius.TopLeft) },
		"border-top-right-radius":    func(s *computed.Computed) string { return cornerCSS(s.Radius.TopRight) },
		"border-bottom-right-radius": func(s *computed.Computed) string { return cornerCSS(s.Radius.BottomRight) },
		"border-bottom-left-radius":  func(s *computed.Computed) string { return cornerCSS(s.Radius.BottomLeft) },
		"border-image-source":        func(s *computed.Computed) string { return image(s.BorderImage.Source) },
		"border-image-slice": func(s *computed.Computed) string {
			b := s.BorderImage.Slice
			switch {
			case b.Left != b.Right:
				return fmt.Sprintf("%s %s %s %s", slice(b.Top), slice(b.Right), slice(b.Bottom), slice(b.Left))
			case b.Bottom != b.Top:
				return fmt.Sprintf("%s %s %s", slice(b.Top), slice(b.Right), slice(b.Bottom))
			case b.Right != b.Top:
				return fmt.Sprintf("%s %s", slice(b.Top), slice(b.Right))
			case b.Top == computed.ImageSlice{}:
				return "100%"
			}
			return slice(b.Top)
		},
		"border-image-repeat": func(s *computed.Computed) string {
			words := map[computed.ImageRepeat]string{computed.RepeatStretch: "stretch", computed.RepeatTile: "repeat",
				computed.RepeatRound: "round", computed.RepeatSpace: "space"}
			r := s.BorderImageRepeat
			if r[0] == r[1] {
				return words[r[0]]
			}
			return words[r[0]] + " " + words[r[1]]
		},
		"box-shadow":    func(s *computed.Computed) string { return shadowsCSS(s.Shadows) },
		"outline-style": func(s *computed.Computed) string { return borderStyle(s.OutlineStyle) },
		"outline-color": func(s *computed.Computed) string { return rgb(s.OutlineColor) },
		"cursor": func(s *computed.Computed) string {
			if s.Cursor == "" {
				return "auto"
			}
			return string(s.Cursor)
		},
		"transition-property": func(s *computed.Computed) string {
			return transitionsCSS(s.Transitions, func(t computed.Transition) string { return t.Property })
		},
		"transition-duration": func(s *computed.Computed) string {
			return transitionsCSS(s.Transitions, func(t computed.Transition) string { return seconds(t.Duration) })
		},
		"transition-delay": func(s *computed.Computed) string {
			return transitionsCSS(s.Transitions, func(t computed.Transition) string { return seconds(t.Delay) })
		},
		"transition-timing-function": func(s *computed.Computed) string {
			return transitionsCSS(s.Transitions, func(t computed.Transition) string { return css.EasingText(t.Easing) })
		},
	}
	for k, f := range compared {
		if _, ok := m[k]; !ok {
			m[k] = f
		}
	}
	for _, side := range []string{"margin-bottom", "margin-left", "padding-right", "padding-bottom"} {
		m[side] = sideCSS(side)
	}
	for _, p := range []string{"padding-top", "padding-left", "margin-top", "margin-right"} {
		m[p] = sideCSS(p)
	}
	m["column-gap"] = func(s *computed.Computed) string { return gapCSS(s.Gap.Width) }
	m["text-shadow"] = func(s *computed.Computed) string {
		if len(s.TextShadows) == 0 {
			return "none"
		}
		var parts []string
		for _, sh := range s.TextShadows {
			parts = append(parts, fmt.Sprintf("%s %s %s %s", rgb(sh.Color), px(sh.X), px(sh.Y), px(sh.Blur)))
		}
		return strings.Join(parts, ", ")
	}
	m["image-rendering"] = func(s *computed.Computed) string { return []string{"auto", "pixelated"}[s.ImageRendering] }
	m["accent-color"] = func(s *computed.Computed) string {
		if s.AccentAuto {
			return "auto"
		}
		return rgb(s.AccentColor)
	}
	m["caret-color"] = func(s *computed.Computed) string { return rgb(s.CaretColor) }
	m["-webkit-text-stroke-width"] = func(s *computed.Computed) string { return px(s.TextStroke.Width) }
	m["-webkit-text-stroke-color"] = func(s *computed.Computed) string { return rgb(s.TextStroke.Color) }
	m["-webkit-text-fill-color"] = func(s *computed.Computed) string { return rgb(s.Fill()) }
	m["object-fit"] = func(s *computed.Computed) string {
		return []string{"fill", "contain", "cover", "none", "scale-down"}[s.ObjectFit]
	}
	m["object-position"] = func(s *computed.Computed) string {
		p := s.ObjectPosition
		return positionCSS(p.X, p.FromRight) + " " + positionCSS(p.Y, p.FromBottom)
	}
	m["transform-origin"] = func(s *computed.Computed) string {
		return lengthCSS(s.TransformOrigin.Width) + " " + lengthCSS(s.TransformOrigin.Height)
	}
	return m
}()

func sideCSS(name string) func(s *computed.Computed) string {
	return func(s *computed.Computed) string {
		sides := s.Margin
		if strings.HasPrefix(name, "padding") {
			sides = s.Padding
		}
		switch {
		case strings.HasSuffix(name, "top"):
			return lengthCSS(sides.Top)
		case strings.HasSuffix(name, "right"):
			return lengthCSS(sides.Right)
		case strings.HasSuffix(name, "bottom"):
			return lengthCSS(sides.Bottom)
		}
		return lengthCSS(sides.Left)
	}
}

func gapCSS(l computed.Length) string {
	if l.Kind == computed.Auto {
		return "normal"
	}
	return lengthCSS(l)
}

func aspect(r computed.Ratio) string {
	if r.Value() == 0 {
		return "auto"
	}
	return num(r.Value())
}

// slice writes one side of a border image slice, a percentage with its %.
func slice(s computed.ImageSlice) string {
	if s.Pct {
		return num(s.V) + "%"
	}
	return num(s.V)
}

func image(src string) string {
	if src == "" {
		return "none"
	}
	return `url(` + src + `)`
}

func borderStyle(b computed.BorderStyle) string {
	return []string{"none", "solid", "dashed", "dotted", "inset", "outset", "groove", "ridge", "double", "auto"}[b]
}

// TestTheBordersOfTwoSidesMatchChrome compares border-inline, border-block,
// their parts and the logical overflows with the physical sides Chrome
// gives them, the last declared winning between logical and physical.
func TestTheBordersOfTwoSidesMatchChrome(t *testing.T) {
	fsys := fstest.MapFS{"sides.css": {Data: []byte(`
.a { border-inline: 3px double #c03; border-block: thick dashed; overflow-inline: hidden; overflow-block: auto; }
.b { border: 1px solid; border-inline-width: 2px 5px; border-block-style: groove ridge;
  border-block-color: red blue; border-inline-color: lime; }
.c { border-inline-style: inset outset; border-left: 4px double; overflow: scroll; overflow-block: clip; }
.d { border-block: 6px double green; border-top-width: 1px; border-inline: medium; }
`)}}
	d := usual.Document(css.Stylesheet(fsys, "sides.css"))
	d.Body().Append(html.Div(ui.Class("a")), html.Div(ui.Class("b")), html.Div(ui.Class("c")), html.Div(ui.Class("d")))
	props := map[string]func(s *computed.Computed) string{}
	for _, name := range []string{"overflow-x", "overflow-y"} {
		props[name] = compared[name]
	}
	for _, side := range []string{"top", "right", "bottom", "left"} {
		for _, part := range []string{"width", "style", "color"} {
			name := "border-" + side + "-" + part
			if props[name] = everything[name]; props[name] == nil {
				props[name] = compared[name]
			}
		}
	}
	props["border-bottom-style"] = func(s *computed.Computed) string { return borderStyle(s.BorderStyle.Bottom) }
	matchChromeProps(t, d, props, 2)
}

func TestComputedValuesMatchChrome(t *testing.T) {
	fsys := fstest.MapFS{"values.css": {Data: []byte(`
:root { --w: 40%; }
.a {
  box-sizing: content-box; width: calc(100% - 20px); height: 3em; min-width: min-content; max-width: var(--w);
  min-height: 10px; max-height: fit-content; inset: 1px auto 50% calc(10% + 2px); position: relative;
  aspect-ratio: 16 / 9; margin: 1px 2% auto -3px; padding: 0.5em 1rem 3px 4%;
  display: flex; flex-flow: column-reverse wrap; flex: 2 0 30%; gap: 6px 12%;
  align-items: center; align-self: flex-end; align-content: space-between;
  justify-content: space-evenly; justify-items: start; justify-self: end; order: -2;
}
.g {
  display: grid; grid-template-columns: 10px minmax(0, 1fr) repeat(auto-fill, 20px);
  grid-template-rows: repeat(2, 1fr 2em) fit-content(40%); grid-auto-columns: 50px;
  grid-auto-rows: min-content max-content; grid-auto-flow: column dense; grid-column: 2 / span 3; grid-row: -1;
  z-index: -3; overflow: clip auto;
}
.g2 { grid-auto-columns: 9px; grid: auto-flow dense 40px / 1fr 2fr; }
.g3 { grid: subgrid [a] [b c] repeat(2, [d]) / auto-flow 20px; grid-template-columns: subgrid; }
.t {
  font-family: "Go Mono", monospace; font-size: larger; font-weight: 300; font-style: italic;
  line-height: 20px; letter-spacing: -1px; color: oklch(70% 0.1 200); text-align: right;
  white-space: pre-wrap; overflow-wrap: break-word; text-overflow: ellipsis; visibility: hidden; cursor: grab;
  text-transform: capitalize; font-stretch: semi-condensed; font-variation-settings: "wght" 650, 'wdth' 75.5;
  font-palette: --brand;
}
.t span { font-palette: DARK; }
.l {
  background-color: rgb(1 2 3 / 0.25); border: 2px dashed steelblue; border-left: 4px dotted;
  border-right-color: transparent; border-radius: 3px 10% 0 1em; outline: 1px solid Lime; outline-offset: -2px;
  box-shadow: 1px 2px 3px black, inset 0 0 4px 1px; opacity: 75%;
  transition: opacity 200ms, color 1s ease-in 0.5s, transform 3s cubic-bezier(0.1, 0.7, 1, 0.1);
  border-image-slice: 8 4; background-image: url(img/panel.png); border-image-source: url("img/frame 2.png");
  border-image-repeat: round repeat;
}
.x1 { transform: translate(10px, -4px) rotate(30deg) scale(2, 0.5); transform-origin: left 25%; }
.x2 { transform: skew(10deg, 0.1rad) translateY(1em) scaleX(3); transform-origin: bottom; }
.x3 { transform: matrix(1, 0.5, -0.5, 1, 7, 8) rotate(0.25turn); transform-origin: 3px 4px; }
.ts {
  text-shadow: 1px 2px 3px #000, 0 0 4px; image-rendering: pixelated; accent-color: #ffce76; caret-color: currentColor;
  -webkit-text-stroke: 2.25px rgb(0 0 200 / 0.5); -webkit-text-fill-color: transparent;
}
.ts span { -webkit-text-stroke: currentColor 1.5px; -webkit-text-fill-color: currentColor; }
.f1 { object-fit: cover; object-position: right 4px bottom 10%; }
.f2 { object-fit: scale-down; object-position: left; }
.l2 { border-width: thin medium thick 0; border-style: solid; transition: none; flex: none; margin: 0 auto; }
.i { padding: inherit; color: initial; width: unset; border-top-color: inherit; }
`)}}
	d := usual.Document(css.Stylesheet(fsys, "values.css"))
	d.Body().Append(
		html.Div(css.Style("display: none"),
			html.Div(ui.Class("a"), html.Span(ui.Class("i"))),
			html.Div(ui.Class("g")), html.Div(ui.Class("g2")), html.Div(ui.Class("g3")),
			html.P(ui.Class("t"), html.Span()),
			html.Div(ui.Class("l"), html.Span(ui.Class("i"))),
			html.Div(ui.Class("l2")),
			html.Button(ui.Class("t", "l")),
			html.Div(ui.Class("x1")), html.Div(ui.Class("x2")),
			html.Div(ui.Class("f1")), html.Div(ui.Class("f2")),
			html.Div(ui.Class("ts"), html.Span(css.Style("color: #0f0"))),
			html.Details(html.Summary(ui.Text("list item"))),
			html.Details(html.Summary(css.Style("display: block"), ui.Text("block"))),
		),
	)
	matchChromeProps(t, d, everything, 2)
}

var oklchRE = regexp.MustCompile(`oklch\(([-\d.e]+) ([-\d.e]+) ([-\d.e]+)(?: / ([-\d.e]+))?\)`)

// oklchToRGB rewrites Chrome's oklch() colours as rgb(), as ui computes
// them.
func oklchToRGB(s string) string {
	return oklchRE.ReplaceAllStringFunc(s, func(m string) string {
		p := oklchRE.FindStringSubmatch(m)
		f := func(i int) float64 { v, _ := strconv.ParseFloat(p[i], 64); return v }
		l, c, h := f(1), f(2), f(3)*math.Pi/180
		a, b := c*math.Cos(h), c*math.Sin(h)
		lr := l + 0.3963377774*a + 0.2158037573*b
		mr := l - 0.1055613458*a - 0.0638541728*b
		sr := l - 0.0894841775*a - 1.2914855480*b
		l3, m3, s3 := lr*lr*lr, mr*mr*mr, sr*sr*sr
		lin := [3]float64{
			4.0767416621*l3 - 3.3077115913*m3 + 0.2309699292*s3,
			-1.2684380046*l3 + 2.6097574011*m3 - 0.3413193965*s3,
			-0.0041960863*l3 - 0.7034186147*m3 + 1.7076147010*s3,
		}
		var ch [3]int
		for i, v := range lin {
			v = min(max(v, 0), 1)
			if v <= 0.0031308 {
				v *= 12.92
			} else {
				v = 1.055*math.Pow(v, 1/2.4) - 0.055
			}
			ch[i] = int(math.Round(v * 255))
		}
		if p[4] != "" && f(4) < 1 {
			return fmt.Sprintf("rgba(%d, %d, %d, %s)", ch[0], ch[1], ch[2], p[4])
		}
		return fmt.Sprintf("rgb(%d, %d, %d)", ch[0], ch[1], ch[2])
	})
}

// matrixCSS composes transform functions into Chrome's matrix(), in
// points (translations here have no percentages).
func matrixCSS(ops []computed.TransformOp) string {
	if len(ops) == 0 {
		return "none"
	}
	m := [6]float64{1, 0, 0, 1, 0, 0}
	mul := func(n [6]float64) {
		m = [6]float64{
			m[0]*n[0] + m[2]*n[1], m[1]*n[0] + m[3]*n[1],
			m[0]*n[2] + m[2]*n[3], m[1]*n[2] + m[3]*n[3],
			m[0]*n[4] + m[2]*n[5] + m[4], m[1]*n[4] + m[3]*n[5] + m[5],
		}
	}
	for _, op := range ops {
		a := func(i int) float64 { return float64(op.A[i]) }
		switch op.Kind {
		case computed.Translate:
			mul([6]float64{1, 0, 0, 1, float64(op.X.Px), float64(op.Y.Px)})
		case computed.ScaleOp:
			mul([6]float64{a(0), 0, 0, a(1), 0, 0})
		case computed.Rotate:
			mul([6]float64{math.Cos(a(0)), math.Sin(a(0)), -math.Sin(a(0)), math.Cos(a(0)), 0, 0})
		case computed.Skew:
			mul([6]float64{1, math.Tan(a(1)), math.Tan(a(0)), 1, 0, 0})
		case computed.Matrix:
			mul([6]float64{a(0), a(1), a(2), a(3), a(4), a(5)})
		case computed.Perspective, computed.Matrix3D:
			// the pages compared with Chrome here are 2D
		}
	}
	parts := make([]string, 6)
	for i, v := range m {
		parts[i] = strconv.FormatFloat(v, 'f', 6, 64)
	}
	return "matrix(" + strings.Join(parts, ", ") + ")"
}

func TestTransformsMatchChrome(t *testing.T) {
	fsys := fstest.MapFS{"t.css": {Data: []byte(`
div { width: 100px; height: 20px; }
.x1 { transform: translate(10px, -4px) rotate(30deg) scale(2, 0.5); }
.x2 { transform: skew(10deg, 0.1rad) translateY(1em) scaleX(3); }
.x3 { transform: matrix(1, 0.5, -0.5, 1, 7, 8) rotate(0.25turn); }
.x4 { transform: scaleY(150%) skewY(-20deg) translateX(2rem); }
.x5 { transform: none; }
`)}}
	d := usual.Document(css.Stylesheet(fsys, "t.css"))
	for _, c := range []string{"x1", "x2", "x3", "x4", "x5"} {
		d.Body().Append(html.Div(ui.Class(c)))
	}
	matchChromeProps(t, d, map[string]func(*computed.Computed) string{
		"transform": func(s *computed.Computed) string { return matrixCSS(s.Transform) },
	}, 2)
}

// pageURL is a url Chrome resolved against the exported page's folder.
var pageURL = regexp.MustCompile(`url\("file://[^"]*/ember-chrome-[^/"]+/([^"]*)"\)`)

var numberRE = regexp.MustCompile(`-?\d*\.?\d+(?:e-?\d+)?`)

// sameNumbers reports whether a and b differ only in how their numbers
// are written, each within 0.01.
func sameNumbers(a, b string) bool {
	if numberRE.ReplaceAllString(a, "#") != numberRE.ReplaceAllString(b, "#") {
		return false
	}
	na, nb := numberRE.FindAllString(a, -1), numberRE.FindAllString(b, -1)
	for i := range na {
		x, _ := strconv.ParseFloat(na[i], 64)
		y, _ := strconv.ParseFloat(nb[i], 64)
		if math.Abs(x-y) > 0.01 {
			return false
		}
	}
	return true
}

func TestTransitionsMatchChrome(t *testing.T) {
	fsys := fstest.MapFS{"t.css": {Data: []byte(`
div { width: 100px; height: 20px; color: #000; background-color: rgba(255, 0, 0, 0.2); opacity: 1;
  border: 2px solid navy; box-shadow: 0 0 0 #000; transform: rotate(0deg) translate(0px, 0px);
  transition: color 1s linear, background-color 1s ease-in, opacity 2s ease-out 0.1s, border-color 1s steps(4),
    box-shadow 1s cubic-bezier(0.2, 0.7, 0.4, 1), transform 1s ease-in-out; }
div.on { color: #fff; background-color: #00f; opacity: 0.2; border-color: gold;
  box-shadow: 6px 8px 10px rgba(0, 0, 0, 0.5); transform: rotate(90deg) translate(40px, 10px); }
div.on > span { color: inherit; }
div.x { transform: rotate(10deg); }
div.x.on { transform: scale(2, 1.5) skewX(20deg) translate(30px, -6px); }
`)}}
	d := usual.Document(css.Stylesheet(fsys, "t.css"))
	d.Body().Append(html.Div(html.Span(ui.Text("label"))), html.Div(ui.Class("x")))
	d.Layout(geom.V2(800, 600))
	tr := css.NewTransitions()
	tr.Compute(d.HTML(), d.Sheets())
	shownProps := map[string]func(*computed.Computed) string{
		"color":             compared["color"],
		"background-color":  compared["background-color"],
		"opacity":           compared["opacity"],
		"border-top-color":  compared["border-top-color"],
		"border-left-color": compared["border-left-color"],
		"box-shadow":        everything["box-shadow"],
		"transform":         func(s *computed.Computed) string { return matrixCSS(s.Transform) },
	}
	script := holdAtStart + `els.forEach(e => getComputedStyle(e).color);
	document.querySelectorAll("div").forEach(e => e.classList.add("on"));
	els.forEach(e => getComputedStyle(e).color);
	document.getAnimations().forEach(a => { a.pause(); a.currentTime = 350; });`
	then := func() {
		dom.Walk(d.HTML(), func(n *dom.Node) bool {
			if dom.TagOf(n) == dom.Div {
				n.AddClass("on")
			}
			return true
		})
		tr.Compute(d.HTML(), d.Sheets())
		tr.Step(0.35)
	}
	matchChromeShown(t, d, shownProps, 2, script, then, func(n *dom.Node) *computed.Computed { return dom.Data(n).Shown })
}

func TestAnimationsMatchChrome(t *testing.T) {
	src := `
@keyframes fade { from { opacity: 0 } }
@keyframes slide { from { transform: translateX(-40px); opacity: 0 } to { transform: none } }
@keyframes spin { to { transform: rotate(360deg) } }
@keyframes pulse { 0%, 100% { background-color: #102030 } 50% { background-color: #f0e0d0;
  animation-timing-function: steps(3, end) } }
@keyframes grow { from { width: 0 } to { width: 160px } }
@keyframes flip { from { text-align: right; z-index: 5 } 60% { visibility: hidden } to { text-align: center } }
@keyframes ink { to { color: #fff; border-color: #f00 } }
@keyframes shift { 30% { transform: translate(2em, 1px) scale(1.5) } }
div { width: 100px; height: 10px; position: relative; color: #000; background-color: #fff;
  border: 1px solid; font-size: 10px; }
.a { animation: fade 1s ease-out forwards }
.b { animation: slide 0.8s cubic-bezier(0.2, 0.7, 0.4, 1) 0.2s both }
.c { animation: spin 1s linear infinite }
.d { animation: pulse 2s ease-in-out infinite alternate }
.e { animation: grow 1.6s linear -0.3s 2 reverse }
.f { animation: flip 2s linear forwards }
.g { animation: ink 1s linear 0.5s 1.5 alternate-reverse backwards }
.h { opacity: 0.5 !important; animation: fade 1s linear }
.i { animation: fade 1s linear paused, spin 2s linear }
.j { animation: shift 1.2s ease-in-out infinite }
`
	props := map[string]func(*computed.Computed) string{
		"opacity":          compared["opacity"],
		"color":            compared["color"],
		"background-color": compared["background-color"],
		"border-top-color": compared["border-top-color"],
		"text-align":       compared["text-align"],
		"z-index":          compared["z-index"],
		"visibility":       compared["visibility"],
		"width":            everything["width"],
		"transform":        func(s *computed.Computed) string { return matrixCSS(s.Transform) },
	}
	for _, at := range []float32{0.1, 0.35, 0.9, 1.7, 3.1} {
		t.Run(fmt.Sprint(at), func(t *testing.T) {
			d := usual.Document(css.Stylesheet(fstest.MapFS{"a.css": {Data: []byte(src)}}, "a.css"))
			for _, c := range []string{"a", "b", "c", "d", "e", "f", "g", "h", "i", "j"} {
				d.Body().Append(html.Div(ui.Class(c), html.Span(ui.Text(c))))
			}
			tr := css.NewTransitions()
			tr.Compute(d.HTML(), d.Sheets())
			script := fmt.Sprintf(`document.getAnimations().forEach(a => {
	const paused = a.playState === "paused";
	a.pause();
	if (!paused) a.currentTime = %v;
});`, at*1000)
			then := func() {
				tr.Step(at)
				tr.Compute(d.HTML(), d.Sheets())
			}
			matchChromeShown(t, d, props, 2, script, then, func(n *dom.Node) *computed.Computed { return dom.Data(n).Shown })
		})
	}
}

// TestLogicalAnimationsMatchChrome has keyframes and transitions of
// logical properties run on elements of either direction, which move
// their right side under rtl.
func TestLogicalAnimationsMatchChrome(t *testing.T) {
	src := `
@keyframes in { from { margin-inline-start: 40px; padding-inline-end: 0 }
  to { margin-inline-start: 0; padding-inline-end: 20px } }
@keyframes ink { to { border-inline-start-color: #f00; inset-inline-end: 30px } }
@keyframes both { to { margin-inline: 10px 50px } }
div { width: 100px; height: 10px; position: relative; left: 0; right: 0; border: 2px solid #000; margin: 0;
  padding: 0; }
.rtl { direction: rtl; }
.a { animation: in 1s linear }
.b { animation: ink 1s linear }
.c { animation: both 1s linear }
.t { transition: margin-inline-start 1s linear, padding-inline 1s linear, border-inline-end-color 1s linear; }
.t.on { margin-inline-start: 60px; padding-left: 20px; padding-right: 30px; border-right-color: #0f0; }
`
	props := map[string]func(*computed.Computed) string{
		"margin-left":        everything["margin-left"],
		"margin-right":       compared["margin-right"],
		"padding-left":       compared["padding-left"],
		"padding-right":      everything["padding-right"],
		"left":               func(s *computed.Computed) string { return lengthCSS(s.Inset.Left) },
		"right":              func(s *computed.Computed) string { return lengthCSS(s.Inset.Right) },
		"border-left-color":  compared["border-left-color"],
		"border-right-color": func(s *computed.Computed) string { return rgb(s.BorderColor.Right) },
	}
	d := usual.Document(css.Stylesheet(fstest.MapFS{"a.css": {Data: []byte(src)}}, "a.css"))
	for _, dir := range []string{"ltr", "rtl"} {
		for _, c := range []string{"a", "b", "c", "t"} {
			d.Body().Append(html.Div(ui.Class(c, dir)))
		}
		d.Body().Append(html.Div(ui.Class("rtl"), html.Div(ui.Class("t", dir))))
	}
	tr := css.NewTransitions()
	tr.Compute(d.HTML(), d.Sheets())
	script := holdAtStart + `els.forEach(e => getComputedStyle(e).marginLeft);
	document.querySelectorAll(".t").forEach(e => e.classList.add("on"));
	els.forEach(e => getComputedStyle(e).marginLeft);
	document.getAnimations().forEach(a => { a.pause(); a.currentTime = 350; });`
	then := func() {
		dom.Walk(d.HTML(), func(n *dom.Node) bool {
			if n.HasClass("t") {
				n.AddClass("on")
			}
			return true
		})
		tr.Compute(d.HTML(), d.Sheets())
		tr.Step(0.35)
		tr.Compute(d.HTML(), d.Sheets())
	}
	matchChromeShown(t, d, props, 2, script, then, func(n *dom.Node) *computed.Computed { return dom.Data(n).Shown })
}

// positionCSS is a background-position axis as Chrome computes it: an offset from the end
// edge is calc(100% - offset).
func positionCSS(l computed.Length, fromEnd bool) string {
	if !fromEnd {
		return lengthCSS(l)
	}
	if l.IsPercent && l.Px == 0 {
		return num(100-l.Percent) + "%"
	}
	return "calc(100% - " + lengthCSS(l) + ")"
}

func TestBackgroundsAndPlaceholdersMatchChrome(t *testing.T) {
	fsys := fstest.MapFS{"b.css": {Data: []byte(`
.a { background: url(img/panel.png) no-repeat right 6px center; }
.b { background-position: bottom 4px left; }
.c { background-position: 10px 20%; background-repeat: no-repeat; }
.form { color: #123456; }
.form input::placeholder { color: currentColor; }
textarea::placeholder { color: rebeccapurple; }
.form::selection { background-color: rgba(255, 207, 118, 0.4); }
`)}}
	d := usual.Document(css.Stylesheet(fsys, "b.css"))
	d.Body().Append(
		html.Div(ui.Class("a")), html.Div(ui.Class("b")), html.Div(ui.Class("c")),
		html.Select(html.Option(ui.Text("one"))),
		html.Div(ui.Class("form"), html.Input(ui.Attr("placeholder", "who"))),
		html.Textarea(ui.Attr("placeholder", "notes")),
		html.Input(ui.Attr("placeholder", "plain")),
	)
	raw, err := uichrome.Eval(d, geom.V2(800, 600), `return Array.from(document.body.querySelectorAll("*")).map(e => {
		const s = getComputedStyle(e), p = getComputedStyle(e, "::placeholder");
		const sel = getComputedStyle(e, "::selection");
		return [s.backgroundRepeat, s.backgroundPositionX, s.backgroundPositionY, s.backgroundImage, p.color,
			sel.backgroundColor];
	});`)
	if err != nil {
		t.Fatal(err)
	}
	var want [][6]string
	if err = json.Unmarshal(raw, &want); err != nil {
		t.Fatal(err)
	}
	d.Layout(geom.V2(800, 600))
	var got []*dom.Node
	dom.Walk(d.Body(), func(n *dom.Node) bool {
		if n != d.Body() && !n.IsText() {
			got = append(got, n)
		}
		return true
	})
	if len(got) != len(want) {
		t.Fatalf("ember has %d elements, Chrome %d", len(got), len(want))
	}
	for i, n := range got {
		s := css.StyleOn(d, n)
		selection := ""
		if s.HasSelection {
			selection = rgb(s.SelectionColor)
		}
		ours := [6]string{repeatCSS(s.BackgroundLayer(0).Repeat),
			positionCSS(s.BackgroundLayer(0).Position.X, s.BackgroundLayer(0).Position.FromRight),
			positionCSS(s.BackgroundLayer(0).Position.Y, s.BackgroundLayer(0).Position.FromBottom),
			image(s.BackgroundLayer(0).Image.Source), rgb(s.PlaceholderColor), selection}
		w := want[i]
		if !s.HasPlaceholder || dom.TagOf(n) != dom.Input && dom.TagOf(n) != dom.Textarea {
			ours[4], w[4] = "", ""
		}
		if !s.HasSelection {
			// Chrome's own colour, the system's
			w[5] = ""
		}
		for k := range w {
			if !same("", ours[k], w[k]) {
				t.Errorf("%s %d: ember %q, Chrome %q", where(n), k, ours[k], w[k])
			}
		}
	}
}

// TestTheUASheetMatchesChrome compares the elements whose look comes from
// the user-agent sheet with Chrome's own: hr, p, the headings, monospace
// text, disabled controls and a non-modal dialog, as computed (in a
// display: none box, as the computed-values test does).
func TestTheUASheetMatchesChrome(t *testing.T) {
	d := usual.Document()
	d.Body().Append(html.Div(css.Style("display: none"),
		html.Hr(),
		html.P(ui.Text("p")), html.H1(ui.Text("h1 "), html.Code(ui.Text("code"))), html.H2(ui.Text("h2")),
		html.H3(ui.Text("h3")),
		html.H4(ui.Text("h4")),
		html.Code(ui.Text("code")), html.Kbd(ui.Text("kbd")), html.Samp(ui.Text("samp")), html.Pre(ui.Text("pre")),
		html.Button(ui.Disabled(), ui.Text("b")), html.Input(ui.Type("text"), ui.Disabled(), ui.Value("x")),
		html.Select(ui.Disabled(), html.Option(ui.Disabled(), ui.Text("o"))), html.Textarea(ui.Disabled(), ui.Text("t")),
		html.Dialog(ui.Open(), ui.Text("dialog")),
	))
	matchChromeProps(t, d, uaProps, 3)
}

// uaProps are what the user-agent sheet sets for those elements.
//
//nolint:gochecknoglobals // the user-agent sheet's properties, a test table
var uaProps = func() map[string]func(*computed.Computed) string {
	m := map[string]func(*computed.Computed) string{}
	for _, p := range []string{"display", "position", "opacity", "white-space", "color", "background-color",
		"font-size", "font-weight", "font-family", "border-image-slice"} {
		m[p] = everything[p]
	}
	for _, side := range []string{"top", "right", "bottom", "left"} {
		for _, p := range []string{"margin-", "padding-", "border-%s-width", "border-%s-style", "border-%s-color"} {
			name := p + side
			if strings.Contains(p, "%s") {
				name = fmt.Sprintf(p, side)
			}
			m[name] = everything[name]
		}
	}
	return m
}()

// TestAModalDialogMatchesChromes compares a dialog shown modal with
// Chrome's: fixed, held inside the viewport, and its ::backdrop.
func TestAModalDialogMatchesChromes(t *testing.T) {
	d := usual.Document()
	modal := html.Dialog(ui.Text("modal"))
	d.Body().Append(modal)
	d.Layout(geom.V2(800, 600))
	d.ShowModal(modal)
	props := map[string]func(*computed.Computed) string{
		"position":         compared["position"],
		"border-top-width": compared["border-top-width"],
		"background-color": compared["background-color"],
		"padding-top":      everything["padding-top"],
		"overflow-y":       everything["overflow-y"],
	}
	matchChromeProps(t, d, props, 2)
	backdrop := dom.Data(modal).Backdrop()
	if backdrop == nil {
		t.Fatal("no ::backdrop, Chrome has one")
	}
	if got := dom.Data(backdrop).Style.Background; rgb(got) != "rgba(0, 0, 0, 0.1)" {
		t.Errorf("backdrop %s, Chrome rgba(0, 0, 0, 0.1)", rgb(got))
	}
}

func TestAFocusedElementRestylesItsDescendantsAsChrome(t *testing.T) {
	fsys := fstest.MapFS{"t.css": {Data: []byte(`
.child, .grand, .deep { display: none; }
.lb:focus > .child { display: block; }
.lb:focus > .b > .grand { display: block; }
.lb:focus .deep { display: block; }
`)}}
	d := usual.Document(css.Stylesheet(fsys, "t.css"))
	lb := html.Div(ui.Class("lb"), ui.Attr("tabindex", "0"),
		html.Span(ui.Class("child"), ui.Text("child")),
		html.Div(ui.Class("b"), html.Span(ui.Class("grand"), ui.Text("grand")),
			html.Div(html.Span(ui.Class("deep"), ui.Text("deep")))))
	d.Body().Append(lb)
	d.Layout(geom.V2(800, 600))
	then := func() {
		dom.Walk(d.HTML(), func(n *dom.Node) bool {
			if n.HasClass("lb") {
				dom.SetState(n, dom.Focus, true)
			}
			return true
		})
		d.Layout(geom.V2(800, 600))
	}
	props := map[string]func(*computed.Computed) string{"display": compared["display"]}
	matchChromeFocused(t, d, props, 2, `document.querySelector(".lb").focus();`, then,
		func(n *dom.Node) *computed.Computed { return dom.Data(n).Style })
}
