package css_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/lantervale/ember/ui/css"
	"github.com/lantervale/ember/ui/selector"
)

func TestAnAttributeSelectorReadIsTheOneWrittenInGo(t *testing.T) {
	data := selector.Attr("data-x")

	tests := map[string]selector.Attribute{
		`[data-x]`:         data,
		`[DATA-X]`:         data,
		`[data-x="a"]`:     data.Equals("a"),
		`[data-x=""]`:      data.Equals(""),
		`[data-x~="a"]`:    data.Word("a"),
		`[data-x|="a"]`:    data.Dash("a"),
		`[data-x^="a"]`:    data.Starts("a"),
		`[data-x$="a"]`:    data.Ends("a"),
		`[data-x*="a"]`:    data.Contains("a"),
		`[data-x="a" i]`:   data.Equals("a").CaseInsensitive(),
		`[data-x^="a" s]`:  data.Starts("a").CaseSensitive(),
		`[type="text"]`:    selector.Attr("type").Equals("text"),
		`[type="text" s]`:  selector.Attr("type").Equals("text").CaseSensitive(),
		`[*|data-x="a" i]`: data.Equals("a").CaseInsensitive(),
	}

	for text, want := range tests {
		t.Run(text, func(t *testing.T) {
			read, err := css.ParseSelectors(text)
			require.NoError(t, err)

			attributes := read[0].Compounds()[0].Attributes()

			assert.Equal(t, []selector.Attribute{want}, attributes)
		})
	}
}

func TestAnAttributeSelectorIsWrittenBack(t *testing.T) {
	tests := map[string]string{
		`[data-x]`:        `[data-x]`,
		`[DATA-X = a]`:    `[data-x="a"]`,
		`[data-x~=a]`:     `[data-x~="a"]`,
		`[data-x|=a]`:     `[data-x|="a"]`,
		`[data-x^=a]`:     `[data-x^="a"]`,
		`[data-x$=a]`:     `[data-x$="a"]`,
		`[data-x*=a]`:     `[data-x*="a"]`,
		`[data-x=a I]`:    `[data-x="a" i]`,
		`[data-x=a S]`:    `[data-x="a" s]`,
		`[*|data-x=a]`:    `[*|data-x="a"]`,
		`[|data-x='a"b']`: `[data-x="a\"b"]`,
	}

	for text, want := range tests {
		t.Run(text, func(t *testing.T) {
			read, err := css.ParseSelectors(text)
			require.NoError(t, err)

			assert.Equal(t, want, css.SelectorText(read[0]))
		})
	}
}
