package ios

import (
	"github.com/lantervale/ember/input"
	"github.com/lantervale/ember/internal/inputfeed"
)

// typing turns what the keyboards say into the window's input: the screen's, which gives
// text and erasing only, and one plugged in, which gives its keys as well.
type typing struct {
	in *input.State
	// held are the plugged-in keyboard's keys that are down, and how often each has said
	// what it does: once as it goes down, then at each repeat.
	held map[input.Key]int
}

func newTyping(in *input.State) *typing {
	return &typing{in: in, held: make(map[input.Key]int)}
}

// key is a key of a plugged-in keyboard, by its USB HID usage, going down or up.
func (t *typing) key(usage int, down bool) {
	k, known := keyOf(usage)
	if !known {
		return
	}

	t.in.SetKey(k, down)
	delete(t.held, k)
	if down {
		t.held[k] = 0
	}
}

// insert types text. A new line is the Enter key, as on the other systems.
func (t *typing) insert(text string) {
	for _, r := range text {
		if r == '\n' {
			t.tap(input.KeyEnter)
			continue
		}
		t.in.AddText(r)
	}
}

func (t *typing) erase() { t.tap(input.KeyBackspace) }

// tap presses and lets go of a key the screen's keyboard has no key for. One held on a
// plugged-in keyboard is down already: what it says after the first time is a repeat.
func (t *typing) tap(k input.Key) {
	said, held := t.held[k]
	if !held {
		t.in.SetKey(k, true)
		t.in.SetKey(k, false)
		return
	}

	t.held[k]++
	if said > 0 {
		inputfeed.Of(t.in).AddRepeat(int(k))
	}
}

// The usages of the USB HID keyboard page that follow one another in ember's order.
const (
	usageA     = 0x04
	usageZ     = 0x1d
	usage1     = 0x1e
	usage9     = 0x26
	usageF1    = 0x3a
	usageF12   = 0x45
	usageF13   = 0x68
	usageF24   = 0x73
	usagePad1  = 0x59
	usagePad9  = 0x61
	usageLeft  = 0xe0
	usageRight = 0xe7
)

func keyOf(usage int) (input.Key, bool) {
	switch {
	case usage >= usageA && usage <= usageZ:
		return input.KeyA + input.Key(usage-usageA), true
	case usage >= usage1 && usage <= usage9:
		return input.Key1 + input.Key(usage-usage1), true
	case usage >= usageF1 && usage <= usageF12:
		return input.KeyF1 + input.Key(usage-usageF1), true
	case usage >= usageF13 && usage <= usageF24:
		return input.KeyF13 + input.Key(usage-usageF13), true
	case usage >= usagePad1 && usage <= usagePad9:
		return input.KeyPad1 + input.Key(usage-usagePad1), true
	case usage >= usageLeft && usage <= usageRight:
		return modifiers[usage-usageLeft], true
	}
	k, known := otherKeys[usage]

	return k, known
}

// modifiers are the usages from usageLeft to usageRight.
//
//nolint:gochecknoglobals // a lookup table
var modifiers = [...]input.Key{
	input.KeyLeftControl,
	input.KeyLeftShift,
	input.KeyLeftAlt,
	input.KeyLeftSuper,
	input.KeyRightControl,
	input.KeyRightShift,
	input.KeyRightAlt,
	input.KeyRightSuper,
}

//nolint:gochecknoglobals // a lookup table
var otherKeys = map[int]input.Key{
	0x27: input.Key0,
	0x28: input.KeyEnter,
	0x29: input.KeyEscape,
	0x2a: input.KeyBackspace,
	0x2b: input.KeyTab,
	0x2c: input.KeySpace,
	0x2d: input.KeyMinus,
	0x2e: input.KeyEqual,
	0x2f: input.KeyLeftBracket,
	0x30: input.KeyRightBracket,
	0x31: input.KeyBackslash,
	0x33: input.KeySemicolon,
	0x34: input.KeyApostrophe,
	0x35: input.KeyGraveAccent,
	0x36: input.KeyComma,
	0x37: input.KeyPeriod,
	0x38: input.KeySlash,
	0x39: input.KeyCapsLock,
	0x46: input.KeyPrintScreen,
	0x47: input.KeyScrollLock,
	0x48: input.KeyPause,
	0x49: input.KeyInsert,
	0x4a: input.KeyHome,
	0x4b: input.KeyPageUp,
	0x4c: input.KeyDelete,
	0x4d: input.KeyEnd,
	0x4e: input.KeyPageDown,
	0x4f: input.KeyRight,
	0x50: input.KeyLeft,
	0x51: input.KeyDown,
	0x52: input.KeyUp,
	0x53: input.KeyNumLock,
	0x54: input.KeyPadDivide,
	0x55: input.KeyPadMultiply,
	0x56: input.KeyPadSubtract,
	0x57: input.KeyPadAdd,
	0x58: input.KeyPadEnter,
	0x62: input.KeyPad0,
	0x63: input.KeyPadDecimal,
	0x65: input.KeyMenu,
	0x67: input.KeyPadEqual,
}
