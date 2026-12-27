package css

import (
	"fmt"
	"strings"
)

// fnParam is a url()'s param() modifier: a dashed name, a type or not,
// and a value after a colon; fnURL is url().
const (
	fnParam = "param"
	fnURL   = "url"
)

// urlSpecified writes the url() c of the property name as Chrome writes
// its specified value: its address, then each modifier in the order of
// modifiersInOrder, its param()s as paramSpecified writes them.
func urlSpecified(name string, c Component) string {
	args := items(c.Args)
	address := args[:min(1, len(args))]
	modifiers := modifiersInOrder(c)
	words := make([]string, 0, 1+len(modifiers))
	for _, part := range address {
		words = append(words, specifiedComponent(name, part))
	}
	for _, modifier := range modifiers {
		if isParam(modifier) {
			words = append(words, paramSpecified(name, modifier))
			continue
		}
		words = append(words, modifierText(modifier))
	}

	return fnURL + "(" + strings.Join(words, " ") + ")"
}

// paramSpecified writes param() as Chrome does: its name, its type as
// <type> where type() holds one alone, and ": " before its value.
func paramSpecified(name string, c Component) string {
	head, value := paramParts(c)
	out := fnParam + "(" + head[0].Text
	if typ := paramType(head[1:]); typ != "" {
		out += " " + typ
	}
	return out + ": " + specified(name, value) + ")"
}

// paramParts are param()'s name and type, before its colon, and its value
// after, each without whitespace round it.
func paramParts(c Component) ([]Component, []Component) {
	args := items(c.Args)
	for i, a := range args {
		if a.Kind == Colon {
			return args[:i], trimSpace(args[i+1:])
		}
	}
	return args, nil
}

// paramType is param()'s type as written: <type>, or type() round
// several; "" for none.
func paramType(typ []Component) string {
	if len(typ) == 0 {
		return ""
	}
	if len(typ) == 1 && typ[0].Kind == Function && isFn(typ[0], "type") {
		inner := asWritten(trimSpace(typ[0].Args))
		if single, ok := singleType(inner); ok {
			return single
		}
		return "type(" + inner + ")"
	}
	return strings.ReplaceAll(join(typ), " ", "")
}

// isParam reports a param() modifier.
func isParam(c Component) bool { return c.Kind == Function && isFn(c, fnParam) }

// singleType is text when it names one type alone, <name>.
func singleType(text string) (string, bool) {
	compact := strings.ReplaceAll(text, " ", "")
	if strings.HasPrefix(compact, "<") && strings.HasSuffix(compact, ">") && strings.Count(compact, "<") == 1 {
		return compact, true
	}
	return "", false
}

// checkURLParams refuses a url() whose param() names a type CSS does not
// know.
func checkURLParams(c Component) error {
	for _, part := range items(c.Args) {
		if !isParam(part) {
			continue
		}
		head, _ := paramParts(part)
		typ := paramType(head[1:])
		typ = strings.TrimSuffix(strings.TrimPrefix(typ, "type("), ")")
		if typ == "" {
			continue
		}
		if _, err := parseSyntax(typ); err != nil {
			return fmt.Errorf("param(): %w", err)
		}
	}
	return nil
}
