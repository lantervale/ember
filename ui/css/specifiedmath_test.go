package css_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/lantervale/ember/ui/css"
)

// The cases are web-platform-tests' (css/css-values/*-serialize*.html,
// calc-serialization-002, calc-nesting-002), which Chrome passes.
func TestASpecifiedMathFunctionIsSimplifiedAsChromeWritesIt(t *testing.T) {
	cases := map[string]string{
		"width: calc(1px * NaN)":                                                "calc(NaN * 1px)",
		"width: calc(1in * NaN)":                                                "calc(NaN * 1px)",
		"width: calc(1% * NaN)":                                                 "calc(NaN * 1%)",
		"width: calc(1px * 0 * infinity)":                                       "calc(NaN * 1px)",
		"width: calc(1px * (infinity - infinity))":                              "calc(NaN * 1px)",
		"width: calc(1px * -infinity * -infinity)":                              "calc(infinity * 1px)",
		"width: calc(1px * -infinity)":                                          "calc(-infinity * 1px)",
		"width: calc(1px * 1/infinity)":                                         "calc(0px)",
		"width: calc(1 * min(inFInity*4px, 0px))":                               "calc(0px)",
		"width: calc(1 * clamp(-INFINITY*20px, 0px, infiniTY*10px))":            "calc(0px)",
		"width: calc(1px * clamp(-inFinity, infinity, 10))":                     "calc(10px)",
		"width: calc(1px * max(0, min(10, NaN)))":                               "calc(NaN * 1px)",
		"width: calc(1 * min(NaN * 2px, NaN * 4em))":                            "calc(1 * min(NaN * 1px, NaN * 1em))",
		"width: calc(clamp(NaN * 2em, NaN * 4px, NaN * 8pt))":                   "clamp(NaN * 1em, NaN * 1px, NaN * 1px)",
		"opacity: calc(NaN)":                                                    "calc(NaN)",
		"opacity: calc(1 * clamp(-Infinity, 0, infinity))":                      "calc(0)",
		"animation-duration: calc(1ms * NaN)":                                   "calc(NaN * 1s)",
		"animation-duration: calc(1s * 1/infinity)":                             "calc(0s)",
		"height: calc(1vw + 1em + 1px + 3%)":                                    "calc(3% + 1em + 1px + 1vw)",
		"height: calc(1svb + 1dvh)":                                             "calc(1dvh + 1svb)",
		"width: calc(2 * (10px + 1rem))":                                        "calc(20px + 2rem)",
		"width: calc(2 * (10px - 1rem))":                                        "calc(20px - 2rem)",
		"width: calc(0px - 1 * (min(20%, 20px) - 10px))":                        "calc(0px - (1 * (-10px + min(20%, 20px))))",
		"width: calc(1px + (0.4 * min(1em, 1px)))":                              "calc(1px + (0.4 * min(1em, 1px)))",
		"width: min(1px, 2px)":                                                  "calc(1px)",
		"width: min(1%, 2%, 3%)":                                                "min(1%, 2%, 3%)",
		"width: min(1px, 1em)":                                                  "min(1px, 1em)",
		"width: calc(1in + 1cm)":                                                "calc(133.795px)",
		"transform: rotate(acos(1))":                                            "rotate(calc(0deg))",
		"transform: rotate(calc(acos(-1)))":                                     "rotate(calc(180deg))",
		"transform: rotate(acos(2))":                                            "rotate(calc(NaN * 1deg))",
		"transform: rotate(atan2(1s, 1000ms))":                                  "rotate(calc(45deg))",
		"transform: rotate(atan2(-infinity, -infinity))":                        "rotate(calc(-135deg))",
		"transform: rotate(atan(0.577350269))":                                  "rotate(calc(30deg))",
		"opacity: sin(30deg)":                                                   "calc(0.5)",
		"opacity: calc(sin(30deg) + cos(60deg) + tan(45deg))":                   "calc(2)",
		"opacity: tan(50grad)":                                                  "calc(1)",
		"opacity: cos(0.16666666666turn)":                                       "calc(0.5)",
		"margin-top: clamp(none, 33px, 30px)":                                   "calc(30px)",
		"margin-top: clamp(33px, 30px, none)":                                   "calc(33px)",
		"margin-top: calc(0px - clamp(30px, 100px, 20px))":                      "calc(-30px)",
		"margin-top: calc(0px - clamp(1px, 1em, 1vh))":                          "calc(0px - clamp(1px, 1em, 1vh))",
		"margin-top: clamp(-18px, 3vw, -3vw)":                                   "clamp(-18px, 3vw, -3vw)",
		"text-indent: min(1px + 1%)":                                            "calc(1% + 1px)",
		"text-indent: min(10% + 30px, 5em + 5%)":                                "min(10% + 30px, 5% + 5em)",
		"text-indent: calc(1em + max(10% + 20px) + 5% + min(1em + 10%) + 10px)": "calc(25% + 2em + 30px)",
		"width: max((min(9%, 3px) + 1px) * 2 + 1px, 5em)":                       "max(1px + (2 * (1px + min(9%, 3px))), 5em)",
		"text-indent: calc(min(1%, 2%) + max(3%, 4%) + 10%)":                    "calc(10% + min(1%, 2%) + max(3%, 4%))",
		"orphans: calc(pow(2, sign(1em - 18px)))":                               "calc(pow(2, sign(1em - 18px)))",
		"width: hypot(2px, 40%)":                                                "hypot(2px, 40%)",
		"width: calc(var(--a) + 1px)":                                           "calc(var(--a) + 1px)",
	}
	for declaration, want := range cases {
		decls, warns := css.ParseInline(declaration, css.Browser())
		require.Empty(t, warns, declaration)
		require.Len(t, decls, 1, declaration)
		assert.Equal(t, want, css.SpecifiedOf(decls[0]), declaration)
	}
}
