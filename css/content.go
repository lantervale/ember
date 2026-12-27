package css

import (
	"fmt"
	"strings"

	"github.com/lantervale/ember/internal/computed"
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
		case isContentPicture(c):
			if err := contentPicture(c); err != nil {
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

// isContentPicture reports whether c names a picture among the parts of content.
func isContentPicture(c Component) bool {
	return isCrossFade(c) || isImageSet(c) || c.Kind == URL || isFn(c, fnURL)
}

// contentPicture checks c, a picture among the parts of content.
func contentPicture(c Component) error {
	if isCrossFade(c) {
		return crossFadeTerm(c)
	}
	if isImageSet(c) {
		return imageSetTerm(c)
	}

	return urlTerm(c)
}

// checkCounterFunction checks counter(name, style) or, with fixed 2,
// counters(name, string, style); the style may be left out, and none is no
// style, as the standard has it and Chrome does not. A counter can be asked for by the name none, which no property
// gives one, as in Chrome.
func checkCounterFunction(c Component, fixed int) error {
	parts := splitOn(items(c.Args), func(c Component) bool { return c.Kind == Comma })
	name := strings.ToLower(c.Text)
	if len(parts) < fixed || len(parts) > fixed+1 {
		return fmt.Errorf("%s() takes %d or %d arguments, found %d", name, fixed, fixed+1, len(parts))
	}
	if len(parts[0]) != 1 || parts[0][0].Kind != Ident || cssWide(parts[0][0].Text) {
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

// namesCounter reports whether a counter property can give a counter the name c: a word
// that is none of CSS's own.
func namesCounter(c Component) bool {
	return c.Kind == Ident && !isWord(c, kwNone) && !cssWide(c.Text)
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
		case namesCounter(c):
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
