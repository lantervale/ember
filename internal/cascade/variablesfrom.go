package cascade

import (
	"slices"

	"github.com/lantervale/ember/internal/computed"
	"github.com/lantervale/ember/internal/rules"
)

// handedVariables are the variables an element gives the value of others
// (rules.Declaration.SetFrom), by name.
type handedVariables struct {
	x    *ctx
	from map[string]*rules.Declaration
	// left are the names the language works out, which come after this.
	left map[string]bool
	// open are the names being worked out, each read by the one before it.
	open []string
	done map[string]handed
}

// handed is what came of one: its value, none where the element keeps what it inherits,
// or toLanguage where it reads a variable the language works out.
type handed struct {
	value      computed.Custom
	set        bool
	toLanguage bool
}

// setFrom sets the variables of from, over what the element has once its own values are
// set, and is left with those the language has to work out: it follows a circle through
// its text, which nothing here can.
func (x *ctx) setFrom(from map[string]*rules.Declaration, left []*rules.Declaration) []*rules.Declaration {
	if len(from) == 0 {
		return left
	}

	h := &handedVariables{
		x:    x,
		from: from,
		left: map[string]bool{},
		done: map[string]handed{},
	}
	for _, d := range left {
		if !setsVariable(d) || x.env.props != nil {
			h.left[d.Name()] = true
		}
	}

	own := x.c.Customs.Edit(len(from))
	for _, name := range sortedNames(from) {
		came := h.settle(name)
		if came.toLanguage {
			left = append(left, from[name])
			continue
		}
		if came.set {
			own.Set(name, came.value)
		}
	}
	x.c.Customs = own.Customs()

	return left
}

func sortedNames(from map[string]*rules.Declaration) []string {
	names := make([]string, 0, len(from))
	for name := range from {
		names = append(names, name)
	}
	slices.Sort(names)

	return names
}

// settle is what comes of the variable name, one of from.
func (h *handedVariables) settle(name string) handed {
	if came, done := h.done[name]; done {
		return came
	}
	if at := slices.Index(h.open, name); at >= 0 {
		for _, inCircle := range h.open[at:] {
			h.done[inCircle] = handed{}
		}

		return handed{}
	}

	h.open = append(h.open, name)
	came := h.read(h.from[name].SetFrom())
	h.open = h.open[:len(h.open)-1]

	inCircle, known := h.done[name]
	if known {
		return inCircle
	}
	h.done[name] = came

	return came
}

// read is the value source has on the element: its own, that of the one it follows, or
// its first.
func (h *handedVariables) read(source *rules.Variable) handed {
	for v := range source.Chain() {
		if h.left[v.Name()] {
			return handed{toLanguage: true}
		}
		if h.from[v.Name()] != nil {
			came := h.settle(v.Name())
			if came.set || came.toLanguage {
				return came
			}
		}

		custom, set := h.x.SettledCustom(v.Name())
		_, typed := custom.Value.(*computed.Settled)
		if set && typed && h.x.env.variables.takes(v) {
			return handed{value: custom, set: true}
		}
	}

	return handed{
		value: computed.Custom{Value: source.First()},
		set:   true,
	}
}
