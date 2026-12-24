package kit

import (
	"fmt"
	"strings"

	"github.com/lantervale/ember/ui/css"
	"github.com/lantervale/ember/ui/selector"
	"github.com/lantervale/ember/ui/style"
)

// rule is one rule of kit's look: what it styles, and how. A rule holds typed
// settings (typed), or CSS text until each of its properties has a typed value
// (on, ember#957).
type rule struct {
	subjects     []selector.Subject
	settings     []style.Setting
	declarations []string
}

// typed is the rule that gives subject the settings.
func typed(subject selector.Subject, settings ...style.Setting) rule {
	return rule{
		subjects: []selector.Subject{subject},
		settings: settings,
	}
}

// on is the rule that gives subject the declarations, each CSS text.
func on(subject selector.Subject, declarations ...string) rule {
	return rule{
		subjects:     []selector.Subject{subject},
		declarations: declarations,
	}
}

// also is r for the subjects too, each with its own weight.
func (r rule) also(subjects ...selector.Subject) rule {
	all := make([]selector.Subject, 0, len(r.subjects)+len(subjects))
	all = append(all, r.subjects...)
	all = append(all, subjects...)
	r.subjects = all

	return r
}

// String is r as CSS text.
func (r rule) String() string {
	if len(r.settings) > 0 {
		return r.typedText()
	}

	names := make([]string, 0, len(r.subjects))
	for _, s := range r.subjects {
		names = append(names, fmt.Sprint(s))
	}

	var b strings.Builder
	b.WriteString(strings.Join(names, ", "))
	b.WriteString(" {\n")
	for _, d := range r.declarations {
		b.WriteString("  " + d + ";\n")
	}
	b.WriteString("}\n")

	return b.String()
}

// typedText is r, a rule of typed settings, as CSS text. It panics on a setting
// with no text, which is a mistake in kit's own look.
func (r rule) typedText() string {
	first, others := r.subjects[0], r.subjects[1:]
	set := style.Rule(first, r.settings...).Also(others...)

	text, err := css.RuleText(set)
	if err != nil {
		panic("kit: " + err.Error())
	}

	return text + "\n"
}

// textOf is the rules as CSS text, in order.
func textOf(rules []rule) string {
	var b strings.Builder
	for _, r := range rules {
		b.WriteString(r.String())
	}

	return b.String()
}
