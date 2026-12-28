package css

import (
	"slices"
	"strings"

	"github.com/lantervale/ember/internal/computed"
	"github.com/lantervale/ember/internal/rules"
	"github.com/lantervale/ember/internal/values"
)

// The variables declared in Go (decision 0304) as the language sees them: each is a
// custom property registered with the syntax of its kind, whose value is kept in Go,
// written for a var() to read, and read back from the text a sheet gives it.

// variableSyntax is a kind of variable as the syntax of an @property rule. The parts
// are tried in order: a 0 without a unit is a <length>, never a <length-percentage>.
func variableSyntax(kind rules.VariableKind) string {
	if kind == rules.SizeVariable {
		return "<length> | <length-percentage> | auto | min-content | max-content | fit-content | stretch | none"
	}

	return "<color>"
}

// VariableDefinition is v as the @property rule that would declare it. One that follows
// another has no first value, which @property allows for any syntax alone.
func VariableDefinition(v *rules.Variable) PropertyDefinition {
	if v.Follows() != nil {
		return PropertyDefinition{
			Name:     v.Name(),
			Syntax:   "*",
			Inherits: true,
		}
	}

	return PropertyDefinition{
		Name:     v.Name(),
		Syntax:   variableSyntax(v.Kind()),
		Inherits: true,
		Initial:  customValueText(v.First()),
	}
}

// ofVariable is the registration of v, nil for a first value with no text.
func ofVariable(v *rules.Variable) *registration {
	r, err := register(VariableDefinition(v))
	if err != nil {
		return nil
	}
	if v.Follows() != nil {
		kept, kindErr := parseSyntax(variableSyntax(v.Kind()))
		if kindErr != nil {
			return nil
		}
		r.syntax = kept
	}
	r.variable = v

	return r
}

// addVariables registers variables over what the sheets and the scripts registered,
// scripted being the latter.
func (g *registry) addVariables(variables []*rules.Variable, scripted []*registration) {
	for _, v := range variables {
		r := ofVariable(v)
		if r == nil {
			continue
		}
		if g.props[v.Name()] != nil {
			g.refuse(v, scripted)
		}
		g.props[v.Name()] = r
	}
}

func (g *registry) refuse(v *rules.Variable, scripted []*registration) {
	refused := "its @property rule"
	if slices.ContainsFunc(scripted, func(r *registration) bool { return r.name == v.Name() }) {
		refused = "its registration"
	}
	if g.refused == nil {
		g.refused = map[string]rules.Warning{}
	}

	g.refused[v.Name()] = rules.Warning{
		File: "variable",
		Msg:  v.Name() + " is a variable of the program, a " + v.Kind().String() + ": " + refused + " is left out",
	}
}

// Refused is the warning of the registration of name a variable wins over.
func (g *registry) Refused(name string) (rules.Warning, bool) {
	w, refused := g.refused[name]

	return w, refused
}

// first is the value r's property has where nothing sets it, as the engine keeps it.
func (r *registration) first() any {
	if r.variable != nil {
		return r.variable.First()
	}

	return r.initial
}

// kept is text, a computed value of r's property, as the engine keeps it: a variable's
// in its kind, the very value of like when that has the same text.
func (r *registration) kept(text string, like ...any) any {
	if r == nil || r.variable == nil {
		return text
	}
	for _, value := range like {
		if settled, typed := value.(*computed.Settled); typed && customValueText(settled) == text {
			return settled
		}
	}
	read := variableRead(r.variable.Kind(), text)
	if read == nil {
		return r.variable.First()
	}

	return &computed.Settled{Value: read}
}

// variableRead is text, which the syntax of kind took, as a value of kind; nil for a
// text that is none.
func variableRead(kind rules.VariableKind, text string) any {
	c, alone := soleWord(componentsOf(text))
	if !alone {
		return nil
	}
	if kind == rules.SizeVariable {
		if size, ok := readLength(c); ok {
			return size
		}
		return nil
	}
	if colour, ok := readColourValue(false)(c); ok {
		return colour
	}

	return nil
}

// settledText is the text of a value of Go, as getComputedStyle writes a registered
// property of its kind.
func settledText(settled *computed.Settled) string {
	switch value := settled.Value.(type) {
	case values.ColourValue:
		if value.Kind == values.ColourPlain && !value.Modern {
			return rgbText(value.Plain.SRGB())
		}
		return languageProps[computed.PropColor].write(value)
	case values.Size:
		return languageProps[computed.PropWidth].write(value)
	default:
		return ""
	}
}

// givenInGo is the value of Go d gives a variable, nil for any other declaration.
func givenInGo(d *Declaration) *computed.Settled {
	specified, _ := d.Specified()
	settled, _ := specified.(*computed.Settled)

	return settled
}

// lookupGiven is the variable name an element gives a value of Go in its own font,
// set on it already: in a cycle where the font-size reads it, and then its parent's.
func (r reader) lookupGiven(name string) ([]Component, bool) {
	r.stack = append(r.stack, name)
	r.cycle(computed.PropFontSize)
	r.stack = r.stack[:len(r.stack)-1]

	settled := r.on.SettledCustom
	if r.cyclic[name] {
		settled = r.on.ParentCustom
	}
	custom, set := settled(name)
	if !set {
		return nil, false
	}

	return settledTokens(custom), true
}

// setGiven puts in own what the variable name, given in Go, is once the cycles are
// known.
func (r reader) setGiven(own *computed.Editing, name string) {
	if !r.cyclic[name] {
		return
	}
	custom, set := r.on.ParentCustom(name)
	if !set {
		own.Unset(name)
		return
	}

	own.Set(name, custom)
}

// overVariable is the text of d, a late value over v: a reading of it, or the value a
// function makes of one, "" where that has no text.
func overVariable(d *Declaration, v *rules.Variable) string {
	late, _ := d.Late().(interface{ Written() (any, bool) })
	written, ofFunction := late.Written()
	if !ofFunction {
		return readingText(v.Reading())
	}

	write := languageProps[d.Name()].naming
	if write == nil {
		return ""
	}

	return write(written)
}

// isVariable reports whether name, of a colour or of a term of a calculation, is that
// of a variable, which no other of theirs starts as.
func isVariable(name string) bool { return strings.HasPrefix(name, "--") }

// readingText is a reading of the variable name.
func readingText(name string) string { return "var(" + name + ")" }
