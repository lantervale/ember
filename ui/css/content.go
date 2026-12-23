package css

import (
	"fmt"
	"strings"

	"github.com/lantervale/ember/ui/internal/computed"
	"github.com/lantervale/ember/ui/internal/dom"
)

// listStyles are the list-style-type words ui draws itself, as
// shapes; every other name is a counter style's.
//
//nolint:gochecknoglobals // lookup table
var listStyles = map[string]computed.ListStyle{
	kwDisc: computed.ListDisc, kwNone: computed.ListNone, kwCircle: computed.ListCircle, kwSquare: computed.ListSquare,
	"disclosure-closed": computed.ListDisclosureClosed, "disclosure-open": computed.ListDisclosureOpen,
}

// checkListStyle checks list-style-type: none, a counter style's name,
// symbols() or a string.
func checkListStyle(v []Component) error {
	if len(v) == 1 && (v[0].Kind == String || isWord(v[0], kwNone)) {
		return nil
	}
	if len(v) == 1 && isSymbolsFunction(v[0]) {
		return checkCounterStyleRef(v)
	}
	if checkStyleName(v) == nil {
		return nil
	}
	return fmt.Errorf("expected none, a counter style's name (decimal, lower-roman…), symbols() or a string, found %q",
		join(v))
}

// checkListImage checks list-style-image: none, a url() or a gradient.
func checkListImage(v []Component) error {
	if len(v) == 1 && (isWord(v[0], kwNone) || imageTerm(v[0]) == nil) {
		return nil
	}
	return fmt.Errorf("expected none, url() or a gradient, found %q", join(v))
}

//nolint:gochecknoglobals // lookup table
var quoteWords = map[string]computed.ContentItemKind{
	"open-quote": computed.ContentOpenQuote, "close-quote": computed.ContentCloseQuote,
	"no-open-quote": computed.ContentNoOpenQuote, "no-close-quote": computed.ContentNoCloseQuote,
}

// checkContent checks content: normal, none, or strings, url(), attr(),
// counter(), counters() and the quote words in a row, then, after a /,
// the text that stands for them.
func checkContent(v []Component) error {
	if len(v) == 1 && isWord(v[0], "normal", kwNone) {
		return nil
	}
	alt := false
	seen := 0
	for _, c := range v {
		switch {
		case isSlash(c):
			if alt || seen == 0 {
				return fmt.Errorf("unexpected / in content")
			}
			alt, seen = true, 0
			continue
		case c.Kind == String:
		case c.Kind == Function && strings.EqualFold(c.Text, "attr"):
			if a := items(c.Args); len(a) != 1 || a[0].Kind != Ident {
				return fmt.Errorf("attr() takes one attribute name, found %q", c.String())
			}
		case c.Kind == Function && strings.EqualFold(c.Text, "counter"):
			if err := checkCounterFunction(c, 1); err != nil {
				return err
			}
		case c.Kind == Function && strings.EqualFold(c.Text, "counters") && !alt:
			if err := checkCounterFunction(c, 2); err != nil {
				return err
			}
		case alt:
			return fmt.Errorf("expected a string, attr() or counter() after /, found %q", c.String())
		case isCrossFade(c):
			if err := crossFadeTerm(c); err != nil {
				return err
			}
		case c.Kind == URL || c.Kind == Function && strings.EqualFold(c.Text, "url"):
			if err := urlTerm(c); err != nil {
				return err
			}
		case c.Kind == Ident && quoteWords[strings.ToLower(c.Text)] != 0:
		default:
			return fmt.Errorf("expected normal, none, a string, url(), attr(), counter(), counters() or a quote, found %q",
				c.String())
		}
		seen++
	}
	if seen == 0 {
		return fmt.Errorf("content ends with /")
	}
	return nil
}

// checkCounterFunction checks counter(name, style) or, with fixed 2,
// counters(name, string, style); the style may be left out.
func checkCounterFunction(c Component, fixed int) error {
	parts := splitOn(items(c.Args), func(c Component) bool { return c.Kind == Comma })
	name := strings.ToLower(c.Text)
	if len(parts) < fixed || len(parts) > fixed+1 {
		return fmt.Errorf("%s() takes %d or %d arguments, found %d", name, fixed, fixed+1, len(parts))
	}
	if len(parts[0]) != 1 || parts[0][0].Kind != Ident || isWord(parts[0][0], kwNone) {
		return fmt.Errorf("%s() takes a counter's name first, found %q", name, join(parts[0]))
	}
	if fixed == 2 && (len(parts[1]) != 1 || parts[1][0].Kind != String) {
		return fmt.Errorf("counters() takes a string second, found %q", join(parts[1]))
	}
	if len(parts) > fixed {
		if err := checkCounterStyleRef(parts[fixed]); err != nil {
			return fmt.Errorf("%s(): the counter style: %w", name, err)
		}
	}
	return nil
}

// checkCounters checks counter-reset, counter-increment and counter-set:
// none, or names each with a whole number or none. reversed() is
// refused, as Chrome refuses it.
func checkCounters(v []Component) error {
	if len(v) == 1 && isWord(v[0], kwNone) {
		return nil
	}
	named := false
	for i, c := range v {
		counted := i > 0 && v[i-1].Kind == Ident
		switch {
		case c.Kind == Ident && !isWord(c, kwNone, "inherit", "initial", kwUnset):
			named = true
		case c.Kind == Function && strings.EqualFold(c.Text, "reversed"):
			return fmt.Errorf("reversed() is not supported, as in Chrome; an ol counts down with its reversed attribute")
		case counted && wholeNumber(c) == nil:
		default:
			return fmt.Errorf("expected none, or a counter's name and a whole number, found %q", c.String())
		}
	}
	if !named {
		return fmt.Errorf("expected a counter's name")
	}
	return nil
}

// checkQuotes checks quotes: auto, none, or pairs of strings.
func checkQuotes(v []Component) error {
	if len(v) == 1 && isWord(v[0], "auto", kwNone) {
		return nil
	}
	if len(v) == 0 || len(v)%2 != 0 {
		return fmt.Errorf("quotes takes auto, none or pairs of strings")
	}
	for _, c := range v {
		if c.Kind != String {
			return fmt.Errorf("quotes takes auto, none or pairs of strings, found %q", c.String())
		}
	}
	return nil
}

func contentProps() map[string]prop {
	//nolint:goconst // the content properties' table
	return map[string]prop{
		"content":           contentProp(),
		"counter-reset":     countersProp(func(c *computed.Computed) *[]computed.Counter { return &c.CounterReset }, 0),
		"counter-increment": countersProp(func(c *computed.Computed) *[]computed.Counter { return &c.CounterIncrement }, 1),
		"counter-set":       countersProp(func(c *computed.Computed) *[]computed.Counter { return &c.CounterSet }, 0),
		"quotes":            quotesProp(),
	}
}

// generates reports whether the element n takes ::before and ::after
// boxes: not the ones Chrome gives none (img, br, text fields, select,
// canvas), nor those ui draws whole but a checkbox and a radio, which
// Chrome lays them out in as any block, and a range, a progress bar and
// a meter, which it lays them out among their own parts.
func generates(n *dom.Node) bool {
	switch n.Tag() {
	case dom.Input:
		typ, _ := n.Attr("type")
		t := strings.ToLower(strings.TrimSpace(typ))
		return t == "checkbox" || t == "radio" || t == rangeType
	case dom.Img, dom.Svg, dom.Br, dom.Textarea, dom.Select, dom.Canvas, dom.Iframe, dom.Col,
		dom.Colgroup, dom.Source, dom.TextTag:
		return false
	case dom.Unknown, dom.HTML, dom.Body, dom.Div, dom.Section, dom.Header, dom.Footer, dom.Nav, dom.Main, dom.Aside,
		dom.Article, dom.P, dom.H1, dom.H2, dom.H3, dom.H4, dom.Span, dom.Strong, dom.Em, dom.Code, dom.Label, dom.Button,
		dom.Option, dom.Optgroup, dom.Details, dom.Summary, dom.Dialog, dom.Th, dom.Td, dom.Hr, dom.Kbd, dom.Samp, dom.Pre,
		dom.Caption,
		dom.Ul, dom.Ol, dom.Li, dom.Dl, dom.Dt, dom.Dd, dom.H5, dom.H6, dom.Blockquote, dom.Figure, dom.Figcaption,
		dom.Form, dom.Address, dom.Hgroup, dom.Menu, dom.Search, dom.A, dom.B, dom.I, dom.U, dom.S, dom.Small,
		dom.Abbr, dom.Cite, dom.Mark, dom.Time, dom.Var, dom.Del, dom.Ins, dom.Dfn, dom.Bdi, dom.Bdo, dom.DataElement,
		dom.Ruby, dom.Rb, dom.Rt, dom.Rtc, dom.Rp,
		dom.Center, dom.Big, dom.Font, dom.Sub, dom.Sup, dom.Q, dom.Fieldset, dom.Legend,
		dom.Table, dom.Thead, dom.Tbody, dom.Tfoot, dom.Tr, dom.PictureElement, dom.Progress, dom.Meter:
	}
	return true
}
