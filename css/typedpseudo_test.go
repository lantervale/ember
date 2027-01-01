package css_test

import (
	"reflect"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/lantervale/ember/css"
	"github.com/lantervale/ember/internal/dom"
	"github.com/lantervale/ember/internal/selectors"
	"github.com/lantervale/ember/ui/selector"
)

func TestAPseudoElementBuiltInGoIsItsText(t *testing.T) {
	item := selector.Class("item")
	every := selector.Any()

	tests := map[string]selector.Subject{
		`.item`:                       item,
		`.item::before`:               item.Before(),
		`.item::after`:                item.After(),
		`.item::marker`:               item.Marker(),
		`.item::before::marker`:       item.Before().Marker(),
		`.item::after::marker`:        item.After().Marker(),
		`.item::first-line`:           item.FirstLine(),
		`.item::first-letter`:         item.FirstLetter(),
		`.item::placeholder`:          item.Placeholder(),
		`.item::selection`:            item.Selection(),
		`::selection:window-inactive`: every.InactiveSelection(),
		`.item::backdrop`:             item.Backdrop(),
		`::before`:                    every.Before(),
		`.item:hover::before`:         item.Hover().Before(),
		`#menu > .item::after`:        selector.ID("menu").Child(item).After(),

		`.item::-webkit-scrollbar`:             item.Scrollbar(),
		`.item::-webkit-scrollbar:vertical`:    item.Scrollbar(selector.Vertical),
		`.item::-webkit-scrollbar-track`:       item.ScrollbarTrack(),
		`.item::-webkit-scrollbar-track-piece`: item.ScrollbarTrackPiece(),
		`.item::-webkit-scrollbar-thumb`:       item.ScrollbarThumb(),
		`.item::-webkit-scrollbar-corner`:      item.ScrollbarCorner(),
		`.item::-webkit-scrollbar-button`:      item.ScrollbarButton(),
		`.item::-webkit-resizer`:               item.Resizer(),
		`::-webkit-scrollbar-thumb:horizontal:hover:active`: every.ScrollbarThumb(
			selector.Horizontal,
			selector.Hovered,
			selector.Pressed,
		),
		`::-webkit-scrollbar-button:start:decrement`: every.ScrollbarButton(
			selector.AtStart,
			selector.Decrement,
		),
		`::-webkit-scrollbar-track-piece:end:corner-present:no-button:increment`: every.ScrollbarTrackPiece(
			selector.AtEnd,
			selector.CornerPresent,
			selector.NoButton,
			selector.Increment,
		),

		`.item::-webkit-slider-container`:           item.SliderContainer(),
		`.item::-webkit-slider-runnable-track`:      item.SliderTrack(),
		`.item::-webkit-slider-thumb`:               item.SliderThumb(),
		`.item::-webkit-slider-thumb:hover`:         item.SliderThumb(selector.Hovered),
		`.item::-webkit-progress-inner-element`:     item.ProgressInner(),
		`.item::-webkit-progress-bar`:               item.ProgressBar(),
		`.item::-webkit-progress-value:active`:      item.ProgressValue(selector.Pressed),
		`.item::-webkit-meter-inner-element`:        item.MeterInner(),
		`.item::-webkit-meter-bar`:                  item.MeterBar(),
		`.item::-webkit-meter-optimum-value`:        item.MeterOptimum(),
		`.item::-webkit-meter-suboptimum-value`:     item.MeterSuboptimum(),
		`.item::-webkit-meter-even-less-good-value`: item.MeterEvenLessGood(),
	}

	for text, built := range tests {
		t.Run(text, func(t *testing.T) {
			parsed, err := css.ParseSelectors(text)
			require.NoError(t, err)
			read := parsed[0]
			whole := selectors.Of(built)

			assert.Equal(t, text, css.SelectorText(whole))
			assert.Equal(t, read.String(), whole.String())
			assert.Equal(t, read.Specificity(), whole.Specificity())
			assert.Equal(t, read.PseudoElement(), whole.PseudoElement())
			assert.Equal(t, selectors.PartStates(read), selectors.PartStates(whole))
			assert.Equal(t, selectors.WhileInactive(read), selectors.WhileInactive(whole))
			for _, e := range menuPage() {
				assert.Equal(t, read.Matches(e), whole.Matches(e), "%s.%v", e.TagName(), dom.ClassNames(e))
			}
		})
	}
}

func TestNothingIsAskedOfAPseudoElement(t *testing.T) {
	tests := map[string]struct {
		built   selector.Subject
		methods []string
	}{
		"pseudo-element": {selector.Any().Selection(), []string{"Specificity", "String"}},
		"generated box":  {selector.Any().Before(), []string{"Marker", "Specificity", "String"}},
	}

	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			built := reflect.TypeOf(test.built)

			var methods []string
			for method := range built.Methods() {
				methods = append(methods, method.Name)
			}

			assert.Equal(t, test.methods, methods)
		})
	}
}

func TestTheTextAndTheWeightOfAPseudoElement(t *testing.T) {
	item := selector.Class("item")
	box := item.Before()
	thumb := item.ScrollbarThumb(selector.Vertical)

	assert.Equal(t, ".item::before", box.String())
	assert.Equal(t, selector.Specificity{0, 1, 1}, box.Specificity())
	assert.Equal(t, ".item::before::marker", box.Marker().String())
	assert.Equal(t, selector.Specificity{0, 1, 2}, box.Marker().Specificity())
	assert.Equal(t, ".item::-webkit-scrollbar-thumb:vertical", thumb.String())
	assert.Equal(t, selector.Specificity{0, 2, 1}, thumb.Specificity())
	assert.Equal(t, ".item", item.String())
}
