package css

import (
	"fmt"
	"math"
	"strings"

	"github.com/lantervale/ember/ui/internal/computed"
)

// describedTimes is a longhand of comma-separated entries that is one part of
// a list of the computed style: read reads one entry, with nothing of the
// element, and list is where the element keeps them until the longhands beside
// it are known. What is inherited is the whole list of the computed style.
func describedTimes[T any](
	read func(c Component) (T, bool),
	list func(x *ctx) *[]T,
	inherit func(dst, src *computed.Computed),
) prop {
	readAll := func(v []Component) ([]T, bool) {
		return readEntries(v, read)
	}

	p := prop{
		set: func(x *ctx, v []Component) {
			*list(x), _ = readAll(v)
		},
		inherit: inherit,
		anim:    anim{kind: still},
		read: func(v []Component) (any, bool) {
			return readAll(v)
		},
		place: func(x *ctx, s any) {
			entries, ours := s.([]T)
			if !ours {
				panic(fmt.Sprintf("css: a %T placed on a longhand reading %T", s, entries))
			}

			*list(x) = entries
		},
	}

	return withLate(p, readAll)
}

// readEntries reads a comma-separated list of entries of one component, each
// with read. A list with one that reads as nothing reads as nothing.
func readEntries[T any](v []Component, read func(c Component) (T, bool)) ([]T, bool) {
	entries := make([]T, 0, len(v)/2+1)
	ok := len(v) > 0
	for _, c := range v {
		if c.Kind == Comma {
			continue
		}

		value, reads := read(c)
		entries = append(entries, value)
		ok = ok && reads
	}

	return entries, ok
}

// readTime reads one time in seconds, a negative one as it is.
func readTime(c Component) (float32, bool) {
	seconds, err := duration(c)

	return float32(seconds), err == nil
}

// namedEasings are the timing functions a word names.
//
//nolint:gochecknoglobals // lookup table
var namedEasings = map[string]computed.Easing{
	kwEase:      {},
	kwLinear:    {Kind: computed.Linear},
	kwEaseIn:    {Kind: computed.EaseIn},
	kwEaseOut:   {Kind: computed.EaseOut},
	kwEaseInOut: {Kind: computed.EaseInOut},
	kwStepStart: {Kind: computed.Stepped, Steps: 1, Jump: computed.JumpStart},
	kwStepEnd:   {Kind: computed.Stepped, Steps: 1, Jump: computed.JumpEnd},
}

// stepJumps are the positions steps() takes.
//
//nolint:gochecknoglobals // lookup table
var stepJumps = map[string]computed.StepJump{
	kwStart:     computed.JumpStart,
	kwJumpStart: computed.JumpStart,
	kwEnd:       computed.JumpEnd,
	kwJumpEnd:   computed.JumpEnd,
	kwJumpNone:  computed.JumpNone,
	kwJumpBoth:  computed.JumpBoth,
}

// readEasing reads one timing function.
func readEasing(c Component) (computed.Easing, bool) {
	if timingFunction(c) != nil {
		return computed.Easing{}, false
	}

	name := strings.ToLower(c.Text)
	if c.Kind != Function {
		return namedEasings[name], true
	}

	args := splitOn(items(c.Args), func(c Component) bool { return c.Kind == Comma })
	if name == fnCubicBezier {
		curve := computed.Easing{Kind: computed.CubicBezier}
		for i, arg := range args {
			curve.Curve[i] = arg[0].Num
		}

		return curve, true
	}

	stepped := computed.Easing{
		Kind:  computed.Stepped,
		Steps: int(args[0][0].Num),
	}
	if len(args) == 2 {
		position := strings.ToLower(args[1][0].Text)
		stepped.Jump = stepJumps[position]
	}

	return stepped, true
}

// easingOf is the timing function text writes, ease where it writes none.
func easingOf(text string) computed.Easing {
	written := items(componentsOf(text))
	if len(written) != 1 {
		return computed.Easing{}
	}
	easing, _ := readEasing(written[0])

	return easing
}

// readTransitionTarget reads what one entry of transition-property names, a
// custom property's name as written.
func readTransitionTarget(c Component) (string, bool) {
	if strings.HasPrefix(c.Text, "--") {
		return c.Text, true
	}

	return strings.ToLower(c.Text), true
}

// readDiscrete reads one entry of transition-behavior: whether it is
// allow-discrete.
func readDiscrete(c Component) (bool, bool) {
	return isWord(c, kwAllowDiscrete), true
}

// specifiedAnimationName is one entry of animation-name: a name, or none,
// which a name in quotes can also read.
type specifiedAnimationName struct {
	name string
	none bool
}

func readAnimationName(c Component) (specifiedAnimationName, bool) {
	if isWord(c, kwNone) {
		return specifiedAnimationName{none: true}, true
	}

	return specifiedAnimationName{name: c.Text}, true
}

// readIterations reads one iteration count, +Inf for infinite.
func readIterations(c Component) (float32, bool) {
	if c.Kind == Number {
		return float32(c.Num), true
	}

	return float32(math.Inf(1)), isWord(c, kwInfinite)
}

func readPlayDirection(c Component) (computed.AnimationDirection, bool) {
	for i, name := range animationDirections {
		if isWord(c, name) {
			return computed.AnimationDirection(i), true
		}
	}

	return computed.AnimateNormal, false
}

func readFill(c Component) (computed.AnimationFill, bool) {
	for i, name := range animationFills {
		if isWord(c, name) {
			return computed.AnimationFill(i), true
		}
	}

	return computed.FillNone, false
}

func readPaused(c Component) (bool, bool) {
	return isWord(c, kwPaused), true
}

func readComposite(c Component) (computed.Composite, bool) {
	return compositeOf(c), true
}

// compositeOf reads an animation-composition keyword.
func compositeOf(c Component) computed.Composite {
	switch {
	case isWord(c, "add"):
		return computed.ComposeAdd
	case isWord(c, "accumulate"):
		return computed.ComposeAccumulate
	}

	return computed.ComposeReplace
}
