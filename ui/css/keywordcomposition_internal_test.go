package css

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/lantervale/ember/ui/internal/style"
)

func TestASizingKeywordReplacesWhereItWouldAddToALength(t *testing.T) {
	cases := []struct {
		name string
		src  string
		at   float32
		get  func(*style.Computed) style.Length
		want style.Length
	}{
		{
			"a length to auto, added to a length", `@keyframes w { from { width: 100px } to { width: auto } }
div { width: 100px; animation: w 1s linear; animation-composition: add }`, 0.25,
			func(c *style.Computed) style.Length { return c.Size.Width }, style.Px(200),
		},
		{
			"a length to auto, past the middle", `@keyframes w { from { width: 100px } to { width: auto } }
div { width: 100px; animation: w 1s linear; animation-composition: add }`, 0.75,
			func(c *style.Computed) style.Length { return c.Size.Width }, style.Length{Kind: style.Auto},
		},
		{
			"lengths added to fit-content", `@keyframes w { from { max-width: 100px } to { max-width: 200px } }
div { max-width: fit-content; animation: w 1s linear; animation-composition: add }`, 0.5,
			func(c *style.Computed) style.Length { return c.MaxSize.Width }, style.Px(150),
		},
		{
			"keywords added to a keyword", `@keyframes w { from { min-width: max-content } to { min-width: fit-content } }
div { min-width: min-content; animation: w 1s linear; animation-composition: add }`, 0.25,
			func(c *style.Computed) style.Length { return c.MinSize.Width }, style.Length{Kind: style.MaxContent},
		},
		{
			"a length to auto, allow-keywords", `@keyframes w { from { width: 100px } to { width: auto } }
div { width: 100px; interpolate-size: allow-keywords; animation: w 1s linear; animation-composition: add }`, 0.5,
			func(c *style.Computed) style.Length { return c.Size.Width },
			style.Length{Kind: style.Auto, Sized: true, Scale: 0.5, Px: 150},
		},
		{
			"a length added to a calc-size()", `@keyframes w { from { width: 20px } to { width: 20px } }
div { width: calc-size(auto, size + 10px); animation: w 1s linear; animation-composition: add }`, 0.5,
			func(c *style.Computed) style.Length { return c.Size.Width },
			style.Length{Kind: style.Auto, Sized: true, Scale: 1, Px: 30},
		},
	}
	for _, c := range cases {
		tr, root, d, sheets := animationPage(t, c.src)
		tr.Step(c.at)
		tr.Compute(root, sheets)
		assert.Equal(t, c.want, c.get(styleOf(d)), c.name)
	}
}
