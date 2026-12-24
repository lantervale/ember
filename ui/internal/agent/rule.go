package agent

import (
	"fmt"
	"strings"

	"github.com/lantervale/ember/internal/selectors"
	"github.com/lantervale/ember/ui/selector"
	"github.com/lantervale/ember/ui/style"
)

// rule is one rule of the default sheet: what it styles, how, and when. It has
// settings or, until its values are typed, declarations in CSS text (ember#867).
type rule struct {
	subjects     []selector.Subject
	settings     []style.Setting
	declarations []string
	condition    look
	media        string
}

// look is the look of its own a control must have for a rule to hold.
type look string

const (
	// nativeLook is a control's own look, its appearance not none.
	nativeLook look = selectors.NativeClass
	// baseSelectLook is a select's of appearance: base-select.
	baseSelectLook look = selectors.BaseSelectClass
)

// on is the rule that gives subject the declarations.
func on(subject selector.Subject, declarations ...string) rule {
	return onEach(subjects(subject), declarations...)
}

// onEach is the rule that gives each of the subjects the declarations.
func onEach(all []selector.Subject, declarations ...string) rule {
	return rule{subjects: all, declarations: declarations}
}

// given is the rule that gives subject the settings.
func given(subject selector.Subject, settings ...style.Setting) rule {
	return givenEach(subjects(subject), settings...)
}

// givenEach is the rule that gives each of the subjects the settings.
func givenEach(all []selector.Subject, settings ...style.Setting) rule {
	return rule{subjects: all, settings: settings}
}

// typed is r in Go, false while its values are text.
func (r rule) typed() (style.Ruleset, bool) {
	if r.settings == nil {
		return style.Ruleset{}, false
	}
	if r.media != "" {
		panic("agent: a rule in Go has no @media yet: " + r.media)
	}

	inGo := style.Rule(r.subjects[0], r.settings...).Also(r.subjects[1:]...)
	switch r.condition {
	case nativeLook:
		return inGo.While(style.NativeLook), true
	case baseSelectLook:
		return inGo.While(style.BaseSelectLook), true
	default:
		return inGo, true
	}
}

// while is r for the elements of the look alone.
func (r rule) while(condition look) rule {
	r.condition = condition

	return r
}

// inMedia is r while the media query holds.
func (r rule) inMedia(query string) rule {
	r.media = query

	return r
}

// String is r, whose values are text, as CSS on a line of its own.
func (r rule) String() string {
	names := make([]string, 0, len(r.subjects))
	for _, subject := range r.subjects {
		name := fmt.Sprint(subject)
		if r.condition != "" {
			name += ":" + string(r.condition)
		}
		names = append(names, name)
	}

	text := strings.Join(names, ", ") + " { " + strings.Join(r.declarations, "; ") + "; }"
	if r.media != "" {
		text = "@media " + r.media + " { " + text + " }"
	}

	return text + "\n"
}

func subjects(all ...selector.Subject) []selector.Subject { return all }

// tags are the elements of each of the names.
func tags(names ...string) []selector.Subject {
	all := make([]selector.Subject, len(names))
	for i, name := range names {
		all[i] = selector.Tag(name)
	}

	return all
}

// inputOf is the input of the type kind.
func inputOf(kind string) selector.Selector {
	return selector.Tag("input").Attr(selector.Attr("type").Equals(kind))
}

// lists are the lists of the names standing depth deep, in lists of any kind.
func lists(depth int, names ...string) []selector.Subject {
	if depth == 1 {
		return tags(names...)
	}

	var all []selector.Subject
	for _, outer := range []string{"ul", "ol", "menu"} {
		for _, inner := range lists(depth-1, names...) {
			all = append(all, selector.Tag(outer).Descendant(selectors.Of(inner)))
		}
	}

	return all
}
