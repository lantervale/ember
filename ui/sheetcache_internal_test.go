package ui

import (
	"testing"

	"github.com/stretchr/testify/assert"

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
	a, b, big := "a{color:red}", "b{color:red}", "c{color:red;margin:0}"
	one, two := readForCache(a).Weight(), readForCache(big).Weight()
	c := newSheetCache(one + two)
	parsed := map[string]int{}
	read := func(text string) {
		c.read(sheetKey{text: text}, func() (*rules.Sheet, []rules.Warning) {
			parsed[text]++

			return readForCache(text), nil
		})
	}

	read(a)
	read(b)
	read(a)
	read(big)
	kept, held := c.size()
	read(a)
	read(b)

	assert.Equal(t, 2, kept, "the big one takes the place of one of the two")
	assert.Equal(t, one+two, held)
	assert.Equal(t, map[string]int{a: 1, b: 2, big: 1}, parsed, "b, read longest ago, left first")
}

func TestASheetHeavierThanTheCacheIsNotKept(t *testing.T) {
	text := "d{color:red;margin:0;padding:0}"
	c := newSheetCache(readForCache(text).Weight() - 1)

	c.read(sheetKey{text: text}, func() (*rules.Sheet, []rules.Warning) { return readForCache(text), nil })

	kept, held := c.size()
	assert.Zero(t, kept)
	assert.Zero(t, held)
}

func TestTheLimitOfTheKeptSheetsIsSetAndZeroKeepsNone(t *testing.T) {
	texts := []string{"a{color:red}", "b{color:red}"}
	one := readForCache(texts[0]).Weight()
	c := newSheetCache(10 * one)
	for _, text := range texts {
		c.read(sheetKey{text: text}, func() (*rules.Sheet, []rules.Warning) { return readForCache(text), nil })
	}

	c.setLimit(one)
	kept, held := c.size()
	c.setLimit(0)
	none, _ := c.size()
	c.read(sheetKey{text: texts[0]}, func() (*rules.Sheet, []rules.Warning) { return readForCache(texts[0]), nil })
	still, _ := c.size()
	shared, _ := KeptSheets()

	assert.Equal(t, 1, kept, "a smaller limit lets the least recently read leave")
	assert.Equal(t, one, held)
	assert.Zero(t, none, "a limit of 0 keeps none")
	assert.Zero(t, still)
	assert.Equal(t, DefaultKeptSheets, shared, "what every Document's kept sheets may take by default")
}

func readForCache(text string) *rules.Sheet {
	sheet, _ := rules.CurrentReader().Sheet("t", text, rules.Reading{})

	return sheet
}
