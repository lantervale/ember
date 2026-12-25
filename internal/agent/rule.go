package agent

import (
	"github.com/lantervale/ember/internal/conditions"
	"github.com/lantervale/ember/internal/selectors"
	"github.com/lantervale/ember/ui/selector"
	"github.com/lantervale/ember/ui/style"
)

// rule is one rule of the default look: what it styles, how, and when.
type rule struct {
	style.Ruleset

	media *conditions.List
}

// forcedColors holds while the system gives every page its own few colours.
//
//nolint:gochecknoglobals // a constant of a pointer type: one for its rules, which share it
var forcedColors = func() *conditions.List {
	active := conditions.Is(conditions.ForcedColors, "active")

	return conditions.NewList("(forced-colors: active)", conditions.NewQuery(&active))
}()

// given is the rule that gives subject the settings.
func given(subject selector.Subject, settings ...style.Setting) rule {
	return givenEach(subjects(subject), settings...)
}

// givenEach is the rule that gives each of the subjects the settings.
func givenEach(all []selector.Subject, settings ...style.Setting) rule {
	return rule{Ruleset: style.Rule(all[0], settings...).Also(all[1:]...)}
}

// while is r for the controls of the look alone.
func (r rule) while(condition style.Look) rule {
	r.Ruleset = r.While(condition)

	return r
}

// inMedia is r while media holds.
func (r rule) inMedia(media *conditions.List) rule {
	r.media = media

	return r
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
