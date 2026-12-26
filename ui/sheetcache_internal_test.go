package ui

import (
	"testing"

	"github.com/lantervale/ember/internal/rules"
)

func TestASheetReadTwiceIsParsedOnceByAnyDocument(t *testing.T) {
	text := `.box { width: 200px; }`
	first := prepareSheet(text, AsBrowser())
	second := prepareSheet(text, AsBrowser())
	d := usualDocument(BrowserSheets())
	s := addSheet(d, text)

	if first.whole != second.whole {
		t.Error("two sheets prepared from one text are two parses")
	}
	if s.whole != first.whole {
		t.Error("a Document adding the text parses it again")
	}
	plain := prepareSheet(text)
	elsewhere := prepareSheet(text, AsBrowser(), From("https://a.test/x.css"))
	if plain.whole == first.whole || elsewhere.whole == first.whole {
		t.Error("a sheet read another way, or from another address, is another parse")
	}
}

func TestTheSheetsKeptAreBoundedTheLeastRecentlyReadLeavingFirst(t *testing.T) {
	c := newSheetCache(30)
	parsed := 0
	parse := func(text string) func() (*rules.Sheet, []rules.Warning) {
		return func() (*rules.Sheet, []rules.Warning) {
			parsed++
			return rules.CurrentReader().Sheet("t", text, rules.Reading{})
		}
	}
	a, b, big := "a{color:red}", "b{color:red}", "c{color:red;margin:0}"

	c.read(sheetKey{text: a}, parse(a))
	c.read(sheetKey{text: b}, parse(b))
	c.read(sheetKey{text: a}, parse(a))
	c.read(sheetKey{text: big}, parse(big))
	n, held := c.size()
	c.read(sheetKey{text: b}, parse(b))

	if n != 1 || held != len(big) {
		t.Errorf("%d sheets of %d bytes kept: the big one alone fits a cache of 30 beside the two", n, held)
	}
	if parsed != 4 {
		t.Errorf("%d parses: a, b, the big one, then b again once it left", parsed)
	}
	c.read(sheetKey{text: "d{color:red;margin:0;padding:0}"}, parse("d{color:red;margin:0;padding:0}"))
	if kept, _ := c.size(); kept != 1 {
		t.Errorf("a sheet larger than the cache is not kept: %d kept", kept)
	}
}

func TestTheLimitOfTheKeptSheetsIsSetAndZeroKeepsNone(t *testing.T) {
	c := newSheetCache(100)
	parse := func(text string) func() (*rules.Sheet, []rules.Warning) {
		return func() (*rules.Sheet, []rules.Warning) {
			return rules.CurrentReader().Sheet("t", text, rules.Reading{})
		}
	}
	c.read(sheetKey{text: "a{color:red}"}, parse("a{color:red}"))
	c.read(sheetKey{text: "b{color:red}"}, parse("b{color:red}"))

	c.setLimit(12)
	kept, held := c.size()
	limit := c.limitNow()
	c.setLimit(0)
	none, _ := c.size()
	c.read(sheetKey{text: "a{color:red}"}, parse("a{color:red}"))
	still, _ := c.size()

	if kept != 1 || held != 12 || limit != 12 {
		t.Errorf("a smaller limit lets the least recently read leave: %d kept, %d bytes", kept, held)
	}
	if none != 0 || still != 0 {
		t.Errorf("a limit of 0 keeps none: %d then %d kept", none, still)
	}
	shared, _ := KeptSheets()
	if shared != DefaultKeptSheets {
		t.Errorf("every Document's kept sheets hold %d by default, %d found", DefaultKeptSheets, shared)
	}
}
