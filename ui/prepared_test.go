package ui_test

import (
	"sync"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/lantervale/ember/css"
	"github.com/lantervale/ember/ui"
)

func TestAPreparedSheetIsReadOnAnyGoroutineAndTakenAsAText(t *testing.T) {
	d, box := sheetsDoc()
	prepared := make(chan *css.PreparedSheet)
	go func() { prepared <- css.PrepareSheet(`.box { width: 200px; }`) }()

	s := css.AddPrepared(d, <-prepared)

	assert.InDelta(t, 200, width(d, box), 0.01)
	assert.Equal(t, `.box { width: 200px; }`, css.Text(s))
	assert.Empty(t, d.Warnings())
	s.Remove()
	assert.InDelta(t, 100, width(d, box), 0.01)
}

func TestAPreparedSheetIsInsertedBeforeAnotherAndGivenAsAnOption(t *testing.T) {
	p := css.PrepareSheet(`.box { width: 300px; }`)
	d, box := sheetsDoc(css.CSSPrepared(p))
	require.InDelta(t, 100, width(d, box), 0.01, "the option's sheet comes before the Document's own")

	first := d.StyleSheets()[1]
	early := css.InsertPrepared(d, first, css.PrepareSheet(`.box { width: 200px; }`))

	assert.Len(t, d.StyleSheets(), 3)
	assert.Equal(t, early, d.StyleSheets()[1])
	assert.InDelta(t, 100, width(d, box), 0.01)
	first.Remove()
	assert.InDelta(t, 200, width(d, box), 0.01, "the inserted sheet stands before the removed one")
}

func TestAPreparedSheetIsReadAgainWhereTheDocumentsSettingDiffers(t *testing.T) {
	supported := `@supports (display: block) { .box { width: 200px; } }`
	browser := css.PrepareSheet(supported, ui.AsBrowser())
	plain := css.PrepareSheet(supported)

	d, box := sheetsDoc(ui.BrowserSheets())
	css.AddPrepared(d, browser)
	assert.InDelta(t, 200, width(d, box), 0.01, "a browser's @supports applies")
	assert.Empty(t, d.Warnings())

	again, againBox := sheetsDoc(ui.BrowserSheets())
	css.AddPrepared(again, plain)
	assert.InDelta(t, 200, width(again, againBox), 0.01, "read again as the Document reads its sheets")
	assert.Empty(t, again.Warnings())

	other, otherBox := sheetsDoc()
	css.AddPrepared(other, browser)
	assert.InDelta(t, 100, width(other, otherBox), 0.01, "a plain Document reads @supports as a warning")
	assert.NotEmpty(t, other.Warnings())
}

func TestSheetsArePreparedBesideOneAnother(t *testing.T) {
	texts := []string{
		`.box { width: 200px; }`,
		`@media (min-width: 100px) { .box { width: 300px; } }`,
		`@font-face { font-family: x; src: url(x.woff); } .box { color: red }`,
		`@layer a, b; @layer b { .box { margin: 1px } }`,
	}
	var wg sync.WaitGroup
	prepared := make([]*css.PreparedSheet, len(texts))
	for round := range 4 {
		for i, text := range texts {
			wg.Add(1)
			go func() {
				defer wg.Done()
				p := css.PrepareSheet(text, ui.AsBrowser())
				if round == 0 {
					prepared[i] = p
				}
			}()
		}
		wg.Wait()
	}

	d, box := sheetsDoc(ui.BrowserSheets())
	for _, p := range prepared {
		css.AddPrepared(d, p)
	}

	assert.InDelta(t, 300, width(d, box), 0.01)
}
