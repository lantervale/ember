//ember:token-free
package css

import (
	"strings"

	"github.com/lantervale/ember/internal/conditions"
	"github.com/lantervale/ember/internal/rules"
	"github.com/lantervale/ember/internal/selectors"
)

// RuleText is rule, one written in Go, as CSS text; an error names a property
// whose value has no text. It stands in the @media of its condition (When), if it has
// one. The look it holds in is written as the class the default sheet names it by, which
// a browser does not know.
func RuleText(rule rules.Rule) (string, error) {
	names := make([]string, len(rule.Selectors()))
	for i, sel := range rule.Selectors() {
		names[i] = selectorWritten(sel) + lookWritten(rule.Look())
	}

	declarations := rule.Declarations()
	written := make([]string, len(declarations))
	for i := range declarations {
		text, err := declarationWritten(&declarations[i])
		if err != nil {
			return "", err
		}
		written[i] = text + "; "
	}

	text := strings.Join(names, ", ") + " { " + strings.Join(written, "") + "}"
	if condition := rule.Condition(); condition != nil {
		text = "@media " + conditionText(condition) + " { " + text + " }"
	}

	return text, nil
}

// RulesText is all, rules written in Go, as CSS, each on a line of its own, inside
// media when it is not nil; an error is that of the first rule without a text.
func RulesText(media *conditions.List, all []rules.Rule) (string, error) {
	var written strings.Builder
	for _, rule := range all {
		text, err := RuleText(rule)
		if err != nil {
			return "", err
		}
		written.WriteString(text + "\n")
	}
	if media == nil {
		return written.String(), nil
	}

	return "@media " + mediaWritten(media) + " {\n" + written.String() + "}\n", nil
}

// lookWritten is the class of a look, after a selector; "" for any look.
func lookWritten(look rules.Look) string {
	switch look {
	case rules.NativeLook:
		return ":" + selectors.NativeClass
	case rules.PlainLook:
		return ":" + selectors.PlainClass
	case rules.BaseSelectLook:
		return ":" + selectors.BaseSelectClass
	case rules.AnyLook:
	}

	return ""
}
