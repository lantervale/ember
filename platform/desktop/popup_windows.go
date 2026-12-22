package desktop

import (
	"syscall"
	"unsafe"

	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/input"
)

// canPopUp is true: Win32 pops up a menu where ember asks.
const canPopUp = true

// The Win32 menu flags and calls a pop-up menu uses.
const (
	mfString      = 0x0000
	mfGrayed      = 0x0001
	mfChecked     = 0x0008
	mfPopup       = 0x0010
	mfSeparator   = 0x0800
	tpmReturnCmd  = 0x0100
	tpmRightBtn   = 0x0002
	keyHeldBit    = 0x8000
	vkLButton     = 0x01
	vkRButton     = 0x02
	vkMButton     = 0x04
	vkLShift      = 0xA0
	vkRShift      = 0xA1
	vkLControl    = 0xA2
	vkRControl    = 0xA3
	vkLMenu       = 0xA4
	vkRMenu       = 0xA5
	vkLWin        = 0x5B
	vkRWin        = 0x5C
	firstPopUpTag = 1
)

//nolint:gochecknoglobals // the system's calls, loaded once
var (
	user32           = syscall.NewLazyDLL("user32.dll")
	createPopupMenu  = user32.NewProc("CreatePopupMenu")
	appendMenu       = user32.NewProc("AppendMenuW")
	trackPopupMenu   = user32.NewProc("TrackPopupMenu")
	destroyMenu      = user32.NewProc("DestroyMenu")
	clientToScreen   = user32.NewProc("ClientToScreen")
	getAsyncKeyState = user32.NewProc("GetAsyncKeyState")
)

// point is a Win32 POINT.
type point struct{ x, y int32 }

// popUp shows entries as a Win32 menu at at in the window and gives the
// tag of the item chosen, -1 for none. Icons are not shown on Windows yet,
// and Windows has no items of its own on text.
func (n *native) popUp(entries []popEntry, at geom.Vec2, _ string) int {
	menu := buildPopUp(entries)
	defer destroyMenu.Call(menu) //nolint:errcheck // nothing to do if it fails

	hwnd := uintptr(unsafe.Pointer(n.h.GetWin32Window()))
	p := point{int32(at.X), int32(at.Y)}
	_, _, _ = clientToScreen.Call(hwnd, uintptr(unsafe.Pointer(&p)))

	// A screen left of or above the primary has negative points: they pass
	// as their bits, which the call reads back as a C int.
	x32 := uintptr(int(p.x))
	y32 := uintptr(int(p.y))
	chosen, _, _ := trackPopupMenu.Call(
		menu,
		tpmReturnCmd|tpmRightBtn,
		x32,
		y32,
		0,
		hwnd,
		0,
	)

	return int(chosen) - firstPopUpTag
}

// buildPopUp is a Win32 menu of entries, its submenus within.
func buildPopUp(entries []popEntry) uintptr {
	menu, _, _ := createPopupMenu.Call()
	for _, e := range entries {
		appendPopUpItem(menu, e)
	}

	return menu
}

func appendPopUpItem(menu uintptr, e popEntry) {
	if e.separator {
		_, _, _ = appendMenu.Call(menu, mfSeparator, 0, 0)
		return
	}
	flags := uintptr(mfString)
	if e.disabled {
		flags |= mfGrayed
	}
	if e.checked {
		flags |= mfChecked
	}
	label := e.title
	if e.shortcut != "" {
		label += "\t" + e.shortcut
	}
	text, err := syscall.UTF16PtrFromString(label)
	if err != nil {
		return
	}
	id := uintptr(e.tag + firstPopUpTag)
	if e.submenu != nil {
		flags |= mfPopup
		id = buildPopUp(e.submenu)
	}
	_, _, _ = appendMenu.Call(menu, flags, id, uintptr(unsafe.Pointer(text)))
}

// virtualKeys are each modifier key's Win32 key.
//
//nolint:gochecknoglobals,exhaustive // lookup table of the modifier keys only
var virtualKeys = map[input.Key]uintptr{
	input.KeyLeftShift:    vkLShift,
	input.KeyRightShift:   vkRShift,
	input.KeyLeftControl:  vkLControl,
	input.KeyRightControl: vkRControl,
	input.KeyLeftAlt:      vkLMenu,
	input.KeyRightAlt:     vkRMenu,
	input.KeyLeftSuper:    vkLWin,
	input.KeyRightSuper:   vkRWin,
}

// heldNow reports whether the modifier k is held now, as Win32 knows it.
func heldNow(k input.Key) bool {
	vk, ok := virtualKeys[k]

	return ok && asyncHeld(vk)
}

// virtualButtons are the mouse buttons a pop-up menu takes, as Win32
// keys.
//
//nolint:gochecknoglobals,exhaustive // lookup table of the buttons a menu takes
var virtualButtons = map[input.MouseButton]uintptr{
	input.MouseLeft:   vkLButton,
	input.MouseRight:  vkRButton,
	input.MouseMiddle: vkMButton,
}

// buttonDownNow reports whether the mouse button b is down now.
func buttonDownNow(b input.MouseButton) bool {
	vk, ok := virtualButtons[b]

	return ok && asyncHeld(vk)
}

func asyncHeld(vk uintptr) bool {
	state, _, _ := getAsyncKeyState.Call(vk)

	return state&keyHeldBit != 0
}
