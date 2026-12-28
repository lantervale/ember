package css

import (
	"errors"

	"github.com/lantervale/ember/internal/computed"
)

const (
	kwHanging  = "hanging"
	kwEachLine = "each-line"
)

var (
	_ = writes(computed.PropTextIndent, textIndentText, always)
	_ = specifiedForm(computed.PropTextIndent, textIndentForm)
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
	length := specifiedText(computed.PropTextIndent, []Component{indent.length})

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
