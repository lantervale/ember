package kit

import (
	"fmt"
	"strings"

	"github.com/lantervale/ember/ui/selector"
)

// rule is one rule of kit's look: what it styles, and how. Its declarations are
// still CSS text, each to become a typed value in its place (ember#957).
type rule struct {
	subjects     []selector.Subject
	declarations []string
}

// on is the rule that gives subject the declarations.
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

// textOf is the rules as CSS text, in order.
func textOf(rules []rule) string {
	var b strings.Builder
	for _, r := range rules {
		b.WriteString(r.String())
	}

	return b.String()
}
