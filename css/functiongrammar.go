package css

import (
	"errors"
	"fmt"
	"strings"

	"github.com/lantervale/ember/internal/cascade"
)

// isCall reports whether c calls a custom function: a name of -- alone is none.
func isCall(c Component) bool {
	return c.Kind == Function && strings.HasPrefix(c.Text, "--") && len(c.Text) > 2
}

// checkCalls checks the calls of custom functions in v, wherever they stand: a value
// with a malformed one is dropped as it is read, whether the function exists or not.
func checkCalls(v []Component) error {
	for _, c := range v {
		if isCall(c) {
			if err := checkArguments(c.Args); err != nil {
				return fmt.Errorf("%s(): %w", c.Text, err)
			}
		}
		if err := checkCalls(c.Args); err != nil {
			return err
		}
	}

	return nil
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
	if len(argument) == 1 && argument[0].Kind == LBrace {
		return checkAnyValue(trim(argument[0].Args))
	}
	for _, c := range argument {
		if c.Kind == LBrace {
			return errors.New("an argument with { } in it is in them whole")
		}
	}
	if beginsDeclaration(argument) {
		return errors.New("an argument has no name")
	}

	return checkAnyValue(argument)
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

	return checkCalls(v)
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
