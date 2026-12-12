package menu

import (
	"strings"

	"github.com/lantervale/ember/input"
)

// Mods are the modifiers a shortcut is pressed with.
type Mods uint8

const (
	// Primary is the modifier a system's shortcuts use: Command on macOS,
	// Control elsewhere.
	Primary Mods = 1 << iota
	Shift
	Alt
	// Control is the Control key itself, on macOS too, where Primary is
	// Command.
	Control
)

// modNames are the modifiers in the order a chord writes them.
//
//nolint:gochecknoglobals // lookup table
var modNames = []struct {
	mod  Mods
	name string
}{
	{Primary, "Primary"},
	{Control, "Control"},
	{Alt, "Alt"},
	{Shift, "Shift"},
}

// Chord is a shortcut: a key pressed with modifiers.
type Chord struct {
	Key  input.Key
	Mods Mods
}

// String writes the chord as its modifiers, then its key, each after a
// "+", as Primary+Shift+S: a name for tests and logs, not the label a
// system shows.
func (c Chord) String() string {
	var parts []string
	for _, m := range modNames {
		if c.Mods&m.mod != 0 {
			parts = append(parts, m.name)
		}
	}
	parts = append(parts, c.Key.String())

	return strings.Join(parts, "+")
}
