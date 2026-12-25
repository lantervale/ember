package css

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/lantervale/ember/internal/cascade"
	"github.com/lantervale/ember/internal/computed"
)

func TestALengthLonghandIsReadWithNothingOfTheElement(t *testing.T) {
	t.Parallel()
	l := lengthLanguage()

	_, ok := l.read(nil)
	assert.False(t, ok, "a value of no component reads as nothing")

	s, ok := l.read([]Component{component(t, "margin-top: 2em")})
	assert.True(t, ok)
	assert.InDelta(t, 2, s.Em(), 0)
}

func TestALengthIsResolvedOnTheElementAndInherited(t *testing.T) {
	t.Parallel()
	assert.NotNil(t, languageProps["margin-top"].read, "read once, at parse")

	for text, want := range map[string]computed.Length{
		"auto":             {},
		"2em":              computed.Px(20),
		"3vw":              computed.Px(12),
		"10%":              pct(10),
		"calc(1em - 12px)": computed.Px(-2),
	} {
		on := cascade.Element{Media: Media{Width: 400, Height: 300}}
		style := resolvedOn(t, on, "font-size: 10px; margin-top: "+text)

		assert.Equal(t, want, style.Margin.Top, text)
		assert.Equal(t, want, inheriting(t, style, "margin-top").Margin.Top, text)
	}
}
