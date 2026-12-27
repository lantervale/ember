package style

import "github.com/lantervale/ember/internal/rules"

// SafeTop is how much of the window's top a phone covers, by its notch and its clock: 0 on
// a desktop. It is env(safe-area-inset-top) of a sheet, and changes when the phone is
// turned. Into adds to it:
//
//	style.Bottom(style.Into(style.SafeBottom(), func(covered style.Size) style.Size {
//		return style.Sum(covered, style.Px(12))
//	}))
func SafeTop() *Late[Size] { return covered("safe-area-inset-top") }

// SafeRight is SafeTop on the right.
func SafeRight() *Late[Size] { return covered("safe-area-inset-right") }

// SafeBottom is SafeTop at the bottom, where the home bar is.
func SafeBottom() *Late[Size] { return covered("safe-area-inset-bottom") }

// SafeLeft is SafeTop on the left.
func SafeLeft() *Late[Size] { return covered("safe-area-inset-left") }

// covered is the environment variable name, in points.
func covered(name string) *Late[Size] {
	settle := func(el Element) (Value[Size], bool) {
		kept, _ := el.Environment(name)
		points, _ := kept.(float32)

		return Value[Size]{Specified: Px(float64(points))}, true
	}

	return rules.LateOver(nil, settle)
}

// KeyboardHeight is the height of the keyboard on a phone's screen, from the window's
// bottom edge: 0 while it is put away, and on a desktop. It is env(keyboard-inset-height)
// of a sheet. It holds the home bar's height too, so what stands clear of both takes the
// larger of it and SafeBottom, not their sum.
func KeyboardHeight() *Late[Size] { return covered("keyboard-inset-height") }
