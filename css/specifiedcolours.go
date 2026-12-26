package css

import (
	"math"
	"strconv"
	"strings"

	"github.com/lantervale/ember/internal/values"
)

// specifiedColourText writes c, a colour of lab(), lch(), oklab(), oklch()
// or color(), as the CSSOM serializes a specified colour: a channel
// written as a math function as calc() of its simplified value,
// unclamped, in its own unit; the other channels as computed writes
// them. A relative colour, and a math function not simplified yet (in
// em), are no such colour.
func specifiedColourText(c Component) (string, bool) {
	if c.Kind != Function || !modernColorFunction(strings.ToLower(c.Text)) {
		return "", false
	}
	if hasWord(c.Args, "from") {
		return "", false
	}
	col, err := colourParser{}.read(c)
	if err != nil {
		return "", false
	}

	channels := items(c.Args)
	parts := make([]string, 0, 6)
	fn := spaceFunctions[col.Space]
	if fn == "" {
		fn = fnColor
		parts = append(parts, values.SpaceNames[col.Space])
		channels = channels[1:]
	}
	var alpha *Component
	n := len(channels)
	if n >= 2 && isSlash(channels[n-2]) {
		alpha = &channels[n-1]
		channels = channels[:n-2]
	}
	if len(channels) != 3 {
		return "", false
	}

	for i, channel := range channels {
		text, ok := specifiedChannel(channel, col.Ch[i], col.Missing[i])
		if !ok {
			return "", false
		}
		parts = append(parts, text)
	}
	alphaText, ok := specifiedAlpha(alpha, col)
	if !ok {
		return "", false
	}
	if alphaText != "" {
		parts = append(parts, "/", alphaText)
	}

	return fn + "(" + strings.Join(parts, " ") + ")", true
}

// specifiedChannel writes one channel, v once read and clamped: calc()
// of a math function's value, or v as computed writes it.
func specifiedChannel(written Component, v float64, missing bool) (string, bool) {
	if written.Kind == Function {
		return mathChannel(written)
	}
	return computedChannel(v, missing), true
}

// specifiedAlpha writes the alpha after the slash: calc() of a math
// function's value, none, or col's alpha when it is not 1; "" for none
// written or an alpha of 1.
func specifiedAlpha(written *Component, col values.Colour) (string, bool) {
	switch {
	case written != nil && written.Kind == Function:
		return mathChannel(*written)
	case col.Missing[3]:
		return kwNone, true
	case col.Alpha < 1:
		return computedChannel(col.Alpha, false), true
	}
	return "", true
}

// mathChannel writes a math function as calc() of its simplified value,
// a number, a percentage or an angle; false while it holds what is not
// known yet.
func mathChannel(written Component) (string, bool) {
	d, err := dimOf(written)
	if err != nil {
		return "", false
	}
	switch d.Type() {
	case typePercent:
		pct, ok := d.ConstantPct()
		return "calc(" + calcNumber(pct) + "%)", ok
	case typeAngle:
		deg, ok := d.Constant()
		return "calc(" + calcNumber(deg) + "deg)", ok
	case typeNumber:
		v, ok := d.Constant()
		return "calc(" + calcNumber(v) + ")", ok
	}
	return "", false
}

// calcNumber writes v inside calc(): NaN, infinity and -infinity by
// their names, any other with at most six significant digits.
func calcNumber(v float64) string {
	switch {
	case math.IsNaN(v):
		return "NaN"
	case math.IsInf(v, 1):
		return "infinity"
	case math.IsInf(v, -1):
		return "-infinity"
	case v == 0:
		return "0"
	}
	return strconv.FormatFloat(v, 'g', 6, 64)
}
