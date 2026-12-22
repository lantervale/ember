package css

import (
	"errors"

	"github.com/lantervale/ember/ui/internal/computed"
)

const (
	propTextIndent = "text-indent"
	kwHanging      = "hanging"
	kwEachLine     = "each-line"
)

var (
	_ = writes(propTextIndent, textIndentText, always)
	_ = specifiedForm(propTextIndent, textIndentForm)
)

var errTextIndent = errors.New("text-indent takes a length or a percentage, then hanging and each-line, each once")

// textIndent is a text-indent as given: its length and its keywords.
type textIndent struct {
	length            Component
	hanging, eachLine bool
}

// readTextIndent reads a length or a percentage and hanging and
// each-line, each at most once, in any order.
func readTextIndent(v []Component) (textIndent, error) {
	var indent textIndent
	lengths := 0
	for _, c := range items(v) {
		switch {
		case isWord(c, kwHanging) && !indent.hanging:
			indent.hanging = true
		case isWord(c, kwEachLine) && !indent.eachLine:
			indent.eachLine = true
		case lengthPercent(c) == nil:
			indent.length = c
			lengths++
		default:
			return textIndent{}, errTextIndent
		}
	}
	if lengths != 1 {
		return textIndent{}, errTextIndent
	}

	return indent, nil
}

func checkTextIndent(v []Component) error {
	_, err := readTextIndent(v)

	return err
}

// indentWords are a text-indent's keywords in Chrome's order.
func indentWords(hanging, eachLine bool) string {
	words := ""
	if hanging {
		words += " " + kwHanging
	}
	if eachLine {
		words += " " + kwEachLine
	}

	return words
}

// textIndentForm is a specified text-indent as Chrome serializes it: its
// length, then hanging, then each-line.
func textIndentForm(v []Component) string {
	indent, err := readTextIndent(v)
	if err != nil {
		return specified("", v)
	}
	length := specified("", []Component{indent.length})

	return length + indentWords(indent.hanging, indent.eachLine)
}

// textIndentText is text-indent as getComputedStyle writes it.
func textIndentText(s *computed.Computed) string {
	length := lengthValue(s.TextIndent)
	if length == "" {
		return ""
	}

	return length + indentWords(s.IndentHanging, s.IndentEachLine)
}

// textIndentProp is text-indent: its length moves and adds as lengths do
// when both ends take the same keywords, and flips otherwise.
func textIndentProp() prop {
	return prop{
		set: func(x *ctx, v []Component) {
			indent, _ := readTextIndent(v)
			x.c.TextIndent = x.length(indent.length)
			x.c.IndentHanging, x.c.IndentEachLine = indent.hanging, indent.eachLine
		},
		inherit: func(dst, src *computed.Computed) {
			dst.TextIndent = src.TextIndent
			dst.IndentHanging, dst.IndentEachLine = src.IndentHanging, src.IndentEachLine
		},
		anim: anim{
			kind: interpolated,
			lerp: func(dst, a, b *computed.Computed, t float32) bool {
				if a.IndentHanging != b.IndentHanging || a.IndentEachLine != b.IndentEachLine {
					return false
				}
				moved, ok := anyLength.lerp(a.TextIndent, b.TextIndent, t)
				if !ok {
					return false
				}
				dst.TextIndent = moved
				dst.IndentHanging, dst.IndentEachLine = a.IndentHanging, a.IndentEachLine

				return true
			},
			equal: func(a, b *computed.Computed) bool {
				return a.TextIndent == b.TextIndent && a.IndentHanging == b.IndentHanging &&
					a.IndentEachLine == b.IndentEachLine
			},
			add: func(dst, a, b *computed.Computed, accumulate bool) bool {
				if a.IndentHanging != b.IndentHanging || a.IndentEachLine != b.IndentEachLine {
					return false
				}
				sum, ok := anyLength.add(a.TextIndent, b.TextIndent, accumulate)
				if !ok {
					return false
				}
				dst.TextIndent = sum
				dst.IndentHanging, dst.IndentEachLine = a.IndentHanging, a.IndentEachLine

				return true
			},
		},
	}
}
