package css_test

import (
	"testing"

	"github.com/lantervale/ember/css"
)

func TestAnInfiniteValueComputesToTheGreatestOfItsUnit(t *testing.T) {
	for _, given := range []struct{ property, value, want string }{
		{"margin-left", "calc(infinity * 1px)", "3.35544e+07px"},
		{"margin-left", "calc(-infinity * 1px)", "-3.35544e+07px"},
		{"margin-left", "calc(min(-infinity * 1px, 10px))", "-3.35544e+07px"},
		{"margin-left", "calc(1em / sign(1em - 16px))", "3.35544e+07px"},
		{"width", "calc(NaN * 1px)", "0px"},
		{"margin-left", "calc(100% / sign(1em - 16px))", "3.40282e+38%"},
		{"margin-left", "calc(100% * sign(1em - 6px))", "100%"},
		{"margin-left", "calc(10px + 50% * sign(1em - 6px))", "calc(50% + 10px)"},
		{"margin-left", "calc(100% / sign(1em - 20px))", "-100%"},
		{"z-index", "calc(infinity)", "2147483647"},
		{"z-index", "calc(-infinity)", "-2147483648"},
		{"z-index", "calc(1 / sign(1em - 16px))", "2147483647"},
		{"z-index", "calc(9999999 + 1)", "10000000"},
		{"order", "calc(infinity)", "2.14748e+09"},
		{"margin-left", "1e30px", "3.35544e+07px"},
		{"rotate", "calc(infinity * 1deg)", "2.86708e+15deg"},
		{"rotate", "calc(-infinity * 1turn)", "-2.86708e+15deg"},
		{"transform", "rotate(calc(infinity * 1deg))", "matrix(1, 0, 0, 1, 0, 0)"},
		{"transform", "rotate(calc(-infinity * 1rad))", "matrix(1, 0, 0, 1, 0, 0)"},
		{"transform", "rotate(calc(1deg / sign(1em - 16px)))", "matrix(1, 0, 0, 1, 0, 0)"},
		{"transform", "rotate(90deg)", "matrix(0, 1, -1, 0, 0, 0)"},
	} {
		sheet, warnings := css.Parse("t.css", "p { "+given.property+": "+given.value+" }")
		if len(warnings) > 0 {
			t.Errorf("%s: %s warned %v", given.property, given.value, warnings)
		}

		got := computedUnder(sheet, given.property)
		if got != given.want {
			t.Errorf("%s: %s computed %q, Chrome %q", given.property, given.value, got, given.want)
		}
	}
}
