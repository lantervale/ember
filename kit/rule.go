package kit

import (
	"github.com/lantervale/ember/ui/selector"
	"github.com/lantervale/ember/ui/style"
)

// rule is one rule of kit's look: what it styles, and how.
type rule struct {
	subjects []selector.Subject
	settings []style.Setting
}

// typed is the rule that gives subject the settings.
func typed(subject selector.Subject, settings ...style.Setting) rule {
	return rule{
		subjects: []selector.Subject{subject},
		settings: settings,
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

// ruleset is r as a sheet takes it.
func (r rule) ruleset() style.Ruleset {
	first, others := r.subjects[0], r.subjects[1:]

	return style.Rule(first, r.settings...).Also(others...)
}
