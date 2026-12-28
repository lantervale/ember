package css

import (
	"errors"
	"fmt"
	"slices"
	"strings"

	"github.com/lantervale/ember/internal/cascade"
)

// isCall reports whether c calls a custom function: a name of -- alone is none.
func isCall(c Component) bool {
	return c.Kind == Function && strings.HasPrefix(c.Text, "--") && len(c.Text) > 2
}

// checkSubstituted checks the functions of v that the element replaces, wherever they
// stand: a value with a malformed one is dropped as it is read, whether what the function
// names exists or not.
func checkSubstituted(v []Component) error {
	for _, c := range v {
		var err error
		switch {
		case isCall(c):
			err = checkArguments(c.Args)
		case isReference(c):
			err = checkReference(c.Args)
		}
		if err != nil {
			return fmt.Errorf("%s(): %w", c.Text, err)
		}

		if err = checkSubstituted(c.Args); err != nil {
			return err
		}
	}

	return nil
}

// isReference reports whether c reads a custom property, the environment or an attribute.
func isReference(c Component) bool {
	return c.Kind == Function && (isFn(c, "var") || isFn(c, "env") || isFn(c, "attr"))
}

// checkReference checks what var(), env() or attr() is given: what it names, then after a
// comma what stands for it, which may be empty and may hold commas. What it names is any
// value, worked out on the element: one that is no name leaves the fallback there.
func checkReference(args []Component) error {
	named, fallback := args, []Component(nil)
	if comma := slices.IndexFunc(args, isComma); comma >= 0 {
		named, fallback = args[:comma], args[comma+1:]
	}

	if err := checkWhole(trim(named)); err != nil {
		return err
	}
	if len(trim(fallback)) == 0 {
		return nil
	}

	return checkAnyValue(fallback)
}

// checkArguments checks what a call is given: nothing, or values between commas.
func checkArguments(args []Component) error {
	if len(trim(args)) == 0 {
		return nil
	}

	for _, argument := range splitOn(args, isComma) {
		if err := checkArgument(trim(argument)); err != nil {
			return err
		}
	}

	return nil
}

// checkArgument checks one argument: a value, or one in { }, which may hold commas. A
// value may not begin as a declaration does, a form kept for arguments by name.
func checkArgument(argument []Component) error {
	if beginsDeclaration(argument) {
		return errors.New("an argument has no name")
	}

	return checkWhole(argument)
}

// checkWhole checks v as a value of any type that is in { } whole, or has none.
func checkWhole(v []Component) error {
	if len(v) == 1 && v[0].Kind == LBrace {
		return checkAnyValue(trim(v[0].Args))
	}
	if slices.ContainsFunc(v, isBlock) {
		return errors.New("an argument with { } in it is in them whole")
	}

	return checkAnyValue(v)
}

func isBlock(c Component) bool { return c.Kind == LBrace }

// checkUnsettled checks the value of a declaration of name that only the element can
// check: one of a custom property, which may be empty, or one the element replaces a part
// of, which is in { } whole or has none.
func checkUnsettled(name string, v []Component) error {
	if err := checkSubstituted(v); err != nil {
		return err
	}

	custom := strings.HasPrefix(name, "--")
	switch {
	case name == "--":
		return errors.New("a custom property has a name after its --")
	case custom && len(v) == 0:
		return nil
	case custom:
		return checkAnyValue(v)
	case hasVar(v):
		return checkWhole(v)
	default:
		return nil
	}
}

// beginsDeclaration reports whether v begins with a custom property's name and a colon.
func beginsDeclaration(v []Component) bool {
	if len(v) == 0 || v[0].Kind != Ident || !strings.HasPrefix(v[0].Text, "--") {
		return false
	}
	rest := trim(v[1:])

	return len(rest) > 0 && rest[0].Kind == Colon
}

// checkBodyValue checks the value of a declaration in a function's body, which may be
// empty and is never important.
func checkBodyValue(v []Component) error {
	if len(v) == 0 {
		return nil
	}
	if err := checkAnyValue(v); err != nil {
		return err
	}

	return checkSubstituted(v)
}

// checkAnyValue checks v as a value of any type, CSS Syntax's <declaration-value>: some
// components, with no ! or ; among them, and nothing a browser cannot read in them.
func checkAnyValue(v []Component) error {
	if len(v) == 0 {
		return errors.New("a value is empty")
	}
	for _, c := range v {
		if c.Kind == Semicolon || c.Kind == Delim && c.Text == "!" {
			return fmt.Errorf("a value holds no %q", c.Text)
		}
	}

	return checkReadable(v)
}

// checkReadable checks that v holds, at any depth, no string or address cut short and no
// bracket closed that was not open.
func checkReadable(v []Component) error {
	for _, c := range v {
		if unreadable(c.Kind) {
			return fmt.Errorf("a value holds no %s", c.Kind)
		}
		if err := checkReadable(c.Args); err != nil {
			return err
		}
	}

	return nil
}

func unreadable(kind Kind) bool {
	return kind == BadString || kind == BadURL || kind == RParen || kind == RBracket || kind == RBrace
}

// checkDefault checks the default value v of a parameter of type syn: any, or none, for
// one of any type. One that waits for the element is worked out on it, its calls as they
// are then: a browser keeps the rule whatever they are given.
func checkDefault(syn syntax, v []Component) error {
	if syn.universal && len(v) == 0 {
		return nil
	}
	if err := checkAnyValue(v); err != nil {
		return err
	}
	if syn.universal || hasVar(v) {
		return nil
	}

	blank := cascade.BlankElement()
	if _, ok := readerOn(blank).typed(syn, v); !ok {
		return fmt.Errorf("%q is no %s", join(v), syn)
	}

	return nil
}
