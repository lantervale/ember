//ember:token-free
package css

import (
	"strings"

	"github.com/lantervale/ember/internal/rules"
	"github.com/lantervale/ember/internal/selectors"
)

// RuleText is rule, one written in Go, as CSS text; an error names a property
// whose value has no text. The look it holds in is written as the class the
// default sheet names it by, which a browser does not know.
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

	return strings.Join(names, ", ") + " { " + strings.Join(written, "") + "}", nil
}

// lookWritten is the class of a look, after a selector; "" for any look.
func lookWritten(look rules.Look) string {
	switch look {
	case rules.NativeLook:
		return ":" + selectors.NativeClass
	case rules.BaseSelectLook:
		return ":" + selectors.BaseSelectClass
	case rules.AnyLook:
	}

	return ""
}
