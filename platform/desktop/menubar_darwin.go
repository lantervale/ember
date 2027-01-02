//go:build darwin

package desktop

/*
#cgo CFLAGS: -x objective-c
#cgo LDFLAGS: -framework Cocoa
#import <Cocoa/Cocoa.h>
#include <stdlib.h>

// An item chosen: its tag, and whether its shortcut chose it, which AppKit matches
// before GLFW sees the key, and not a click in the bar.
typedef struct {
	long tag;
	int byKey;
} emberChoice;

// The items chosen since ember last took them.
static emberChoice emberChosenItems[64];
static int emberChosenCount;

extern void emberWakeLoop(void);
extern void emberTraceKey(char *line);

// emberTracef traces a line of the key's way, under EMBER_TRACE_KEYS.
static void emberTracef(NSString *line) {
	emberTraceKey((char *)[line UTF8String]);
}

// emberWatchKeys traces every keyDown AppKit dispatches, before the menu
// or GLFW sees it.
static void emberWatchKeys(void) {
	@autoreleasepool {
		NSEventMask mask = NSEventMaskKeyDown | NSEventMaskKeyUp | NSEventMaskFlagsChanged;
		[NSEvent addLocalMonitorForEventsMatchingMask:mask
			handler:^NSEvent *(NSEvent *e) {
				NSString *kind = @"flags";
				NSString *chars = @"";
				if (e.type == NSEventTypeKeyDown) {
					kind = @"keyDown";
				} else if (e.type == NSEventTypeKeyUp) {
					kind = @"keyUp";
				}
				if (e.type != NSEventTypeFlagsChanged) {
					chars = e.charactersIgnoringModifiers;
				}
				NSString *line = [NSString stringWithFormat:@"appkit: %@ keyCode %d chars %@ modifiers %#lx",
					kind,
					e.keyCode,
					chars,
					(unsigned long)e.modifierFlags];
				emberTracef(line);
				return e;
			}];
	}
}

// emberIsKeyOf reports whether e is the press of it's shortcut, and not a click, a Return in the
// open menu or a key of long before: AppKit does not say what chose an item. The modifiers alone tell,
// as a keyboard may need Shift for the character.
static BOOL emberIsKeyOf(NSEvent *e, NSMenuItem *it) {
	if (e.type != NSEventTypeKeyDown) {
		return NO;
	}
	NSEventModifierFlags commands = NSEventModifierFlagCommand | NSEventModifierFlagControl | NSEventModifierFlagOption;
	NSEventModifierFlags wanted = it.keyEquivalentModifierMask & commands;
	if (wanted) {
		return (e.modifierFlags & commands) == wanted;
	}
	return [e.charactersIgnoringModifiers caseInsensitiveCompare:it.keyEquivalent] == NSOrderedSame;
}

// emberFeignIsKeyOf asks emberIsKeyOf of a key pressed and an item, for a test.
static int emberFeignIsKeyOf(const char *pressed, unsigned long held, const char *key, unsigned long mods) {
	@autoreleasepool {
		NSString *chars = [NSString stringWithUTF8String:pressed];
		NSEvent *e = [NSEvent keyEventWithType:NSEventTypeKeyDown
			location:NSZeroPoint
			modifierFlags:held
			timestamp:0
			windowNumber:0
			context:nil
			characters:chars
			charactersIgnoringModifiers:chars
			isARepeat:NO
			keyCode:0];
		NSMenuItem *it = [[NSMenuItem alloc] initWithTitle:@"" action:nil
			keyEquivalent:[NSString stringWithUTF8String:key]];
		[it setKeyEquivalentModifierMask:mods];
		BOOL is = emberIsKeyOf(e, it);
		[it release];
		return is;
	}
}

@interface EmberMenuTarget : NSObject
- (void)emberChosen:(NSMenuItem *)sender;
- (void)emberChose:(long)tag byKey:(BOOL)byKey;
@end

@implementation EmberMenuTarget
- (void)emberChosen:(NSMenuItem *)sender {
	emberTracef([NSString stringWithFormat:@"menu: item %@ chosen (tag %ld)", [sender title], (long)[sender tag]]);
	[self emberChose:[sender tag] byKey:emberIsKeyOf([NSApp currentEvent], sender)];
}

- (void)emberChose:(long)tag byKey:(BOOL)byKey {
	if (emberChosenCount < 64) {
		emberChosenItems[emberChosenCount].tag = tag;
		emberChosenItems[emberChosenCount].byKey = byKey;
		emberChosenCount++;
	}
	emberWakeLoop();
}
@end

static EmberMenuTarget *emberTarget;

// emberFeignChosen chooses the item of tag as AppKit does, for a test.
static void emberFeignChosen(long tag) {
	@autoreleasepool {
		EmberMenuTarget *target = [[EmberMenuTarget alloc] init];
		NSMenuItem *it = [[NSMenuItem alloc] initWithTitle:@"" action:nil keyEquivalent:@""];
		[it setTag:tag];
		[target emberChosen:it];
		[it release];
		[target release];
	}
}

static void *emberMenuNew(const char *title) {
	@autoreleasepool {
		NSMenu *m = [[NSMenu alloc] initWithTitle:[NSString stringWithUTF8String:title]];
		[m setAutoenablesItems:NO];
		return m;
	}
}

static void emberMenuAddSeparator(void *menu) {
	@autoreleasepool {
		[(NSMenu *)menu addItem:[NSMenuItem separatorItem]];
	}
}

// emberMenuAddItem adds an item to menu: AppKit's selector when given,
// else ember's target with tag, unless it opens submenu, which it takes.
static void emberMenuAddItem(void *menu, const char *title, const char *key, unsigned long mods,
		long tag, const char *selector, int disabled, int checked, void *submenu) {
	@autoreleasepool {
		if (!emberTarget) {
			emberTarget = [[EmberMenuTarget alloc] init];
		}
		NSMenuItem *it = [[NSMenuItem alloc] initWithTitle:[NSString stringWithUTF8String:title]
			action:nil keyEquivalent:[NSString stringWithUTF8String:key]];
		[it setKeyEquivalentModifierMask:mods];
		if (submenu) {
			[it setSubmenu:(NSMenu *)submenu];
			[(NSMenu *)submenu release];
		} else if (selector[0]) {
			[it setAction:NSSelectorFromString([NSString stringWithUTF8String:selector])];
		} else {
			[it setTarget:emberTarget];
			[it setAction:@selector(emberChosen:)];
			[it setTag:tag];
		}
		[it setEnabled:!disabled];
		[it setState:checked ? NSControlStateValueOn : NSControlStateValueOff];
		[(NSMenu *)menu addItem:it];
		[it release];
	}
}

// emberMenuSetMain makes menu the program's menu bar, which takes it, and
// windows the menu where AppKit lists the windows.
static void emberMenuSetMain(void *menu, void *windows) {
	@autoreleasepool {
		[NSApp setMainMenu:(NSMenu *)menu];
		[(NSMenu *)menu release];
		if (windows) {
			[NSApp setWindowsMenu:(NSMenu *)windows];
		}
	}
}

static emberChoice emberTakeChosen(void) {
	emberChoice first = {-1, 0};
	if (emberChosenCount == 0) {
		return first;
	}
	first = emberChosenItems[0];
	emberChosenCount--;
	memmove(emberChosenItems, emberChosenItems + 1, sizeof(emberChoice) * emberChosenCount);
	return first;
}

// emberRegularApp makes the program a regular app, which owns the menu bar
// while in front and shows in the Dock: what GLFW does only when it builds
// its own bar, which ember turns off.
static void emberRegularApp(void) {
	@autoreleasepool {
		[NSApp setActivationPolicy:NSApplicationActivationPolicyRegular];
	}
}

// emberAppName is the program's name, as the Dock shows it, for the
// program's menu; the caller frees it.
static char *emberAppName(void) {
	@autoreleasepool {
		NSString *name = [[NSBundle mainBundle] objectForInfoDictionaryKey:@"CFBundleName"];
		if (![name length]) {
			name = [[NSProcessInfo processInfo] processName];
		}
		return strdup([name UTF8String]);
	}
}

// The C side ends here.
*/
import "C"

import (
	"unsafe"

	"github.com/go-gl/glfw/v3.3/glfw"

	"github.com/lantervale/ember/input"
	"github.com/lantervale/ember/internal/inputfeed"
	"github.com/lantervale/ember/internal/keytrace"
	"github.com/lantervale/ember/internal/wm"
	"github.com/lantervale/ember/platform"
	"github.com/lantervale/ember/platform/menu"
)

// macMenus is the menu bar as last built: the menus it shows, at what
// version, and what each of ember's own items does, by its tag.
type macMenus struct {
	built   bool
	shown   *menu.Menu
	version uint64
	tags    []chosen
}

// bar is the program's menu bar: macOS has one for the program.
//
//nolint:gochecknoglobals // the program's one menu bar
var bar macMenus

// menusBeforeInit turns off the menu bar GLFW builds with its first
// window: ember builds the bar itself.
func menusBeforeInit() {
	glfw.InitHint(glfw.CocoaMenubar, glfw.False)
}

// menusAfterInit makes the program the regular app GLFW makes it when it
// builds its bar: one that owns the menu bar while in front, with its
// icon in the Dock.
func menusAfterInit() {
	C.emberRegularApp()
	if keytrace.On() {
		C.emberWatchKeys()
	}
}

// feignChosen chooses the item of tag as AppKit does when its key
// equivalent is pressed or it is clicked.
func feignChosen(tag int) { C.emberFeignChosen(C.long(tag)) }

// feignIsKeyOf reports whether pressing the character pressed, with the modifiers held, is taken for the
// shortcut of an item of key and mods.
func feignIsKeyOf(pressed string, held uint, key string, mods uint) bool {
	character := C.CString(pressed)
	defer C.free(unsafe.Pointer(character))
	equivalent := C.CString(key)
	defer C.free(unsafe.Pointer(equivalent))

	return C.emberFeignIsKeyOf(character, C.ulong(held), equivalent, C.ulong(mods)) != 0
}

// takeChosen is the tag of the first item chosen and not taken yet, -1 for none, and whether its
// shortcut chose it.
func takeChosen() (int, bool) {
	first := C.emberTakeChosen()

	return int(first.tag), first.byKey != 0
}

// showMenus shows the menus of the window in front, else the primary's,
// in the menu bar, building it again when they changed, then runs what
// was chosen there since the last frame. A hidden run leaves the bar be.
func (d *driver) showMenus() {
	if d.hidden {
		return
	}
	front := d.frontWindow()
	var program *menu.Menu
	if front != nil {
		program = front.Menus()
	}
	if !bar.built || program != bar.shown || program != nil && program.Version() != bar.version {
		bar.build(program)
	}
	for tag, byKey := takeChosen(); tag >= 0; tag, byKey = takeChosen() {
		keytrace.Printf("loop: takes menu tag %d, by its key %t", tag, byKey)
		bar.choose(tag, byKey, front)
	}
}

// frontWindow is the window whose menus the bar shows: the focused one
// with menus, else the primary.
func (d *driver) frontWindow() *platform.Window {
	for win, n := range d.natives {
		if n.focused && win.Menus() != nil {
			return win
		}
	}
	return wm.Primary(d.world)
}

// build makes the menu bar of program anew.
func (b *macMenus) build(program *menu.Menu) {
	name := C.emberAppName()
	app := C.GoString(name)
	C.free(unsafe.Pointer(name))

	b.tags = b.tags[:0]
	root := newMenu("")
	var windows unsafe.Pointer
	for _, top := range macBar(app, program) {
		sub := b.menuOf(top.title, top.submenu)
		if top.windows {
			windows = sub
		}
		b.add(root, barEntry{title: top.title}, sub)
	}
	C.emberMenuSetMain(root, windows)

	b.built = true
	b.shown = program
	b.version = 0
	if program != nil {
		b.version = program.Version()
	}
}

// menuOf is an NSMenu of entries, titled title.
func (b *macMenus) menuOf(title string, entries []barEntry) unsafe.Pointer {
	m := newMenu(title)
	for _, e := range entries {
		if e.separator {
			C.emberMenuAddSeparator(m)
			continue
		}
		var sub unsafe.Pointer
		if e.submenu != nil {
			sub = b.menuOf(e.title, e.submenu)
		}
		b.add(m, e, sub)
	}
	return m
}

// add adds e to the NSMenu m, opening sub when it is not nil; an entry of
// ember's own gets the next tag.
func (b *macMenus) add(m unsafe.Pointer, e barEntry, sub unsafe.Pointer) {
	tag := -1
	if sub == nil && e.selector == "" {
		tag = len(b.tags)
		b.tags = append(b.tags, e.chosen)
	}
	title := C.CString(e.title)
	key := C.CString(e.key)
	selector := C.CString(e.selector)
	C.emberMenuAddItem(
		m,
		title,
		key,
		C.ulong(e.mods),
		C.long(tag),
		selector,
		cBool(e.disabled),
		cBool(e.checked),
		sub,
	)
	C.free(unsafe.Pointer(title))
	C.free(unsafe.Pointer(key))
	C.free(unsafe.Pointer(selector))
}

// choose does what the entry of tag does: runs its item, or, for a role
// without an action, or an item that leaves its key to the window and was
// chosen byKey, presses its chord into front.
func (b *macMenus) choose(tag int, byKey bool, front *platform.Window) {
	if tag >= len(b.tags) {
		return
	}
	c := b.tags[tag]
	if byKey && c.item.KeyGoesToWindow() && front != nil {
		press(front.Input(), c.chord)
		return
	}
	if c.item.Activate() || !c.press || c.item.Disabled() || front == nil {
		return
	}
	press(front.Input(), c.chord)
}

// modifierKeys are the keys a chord's modifiers stand for on macOS.
//
//nolint:gochecknoglobals // lookup table
var modifierKeys = []struct {
	mod menu.Mods
	key input.Key
}{
	{menu.Primary, input.KeyLeftSuper},
	{menu.Control, input.KeyLeftControl},
	{menu.Alt, input.KeyLeftAlt},
	{menu.Shift, input.KeyLeftShift},
}

// press presses chord into in and lets it go, as the keys typed would: the
// input shows the press one frame and the release the next. A modifier
// the hand already holds, as it does for a key equivalent, is left to the
// hand: pressed again it would be let go at once, and the key would show
// without it. It is read raw: a focused text field holding the keyboard
// hides it from Down, not from the hand.
func press(in *input.State, chord menu.Chord) {
	keytrace.Printf("menu: presses %s mods %#x into the input", chord.Key, int(chord.Mods))
	feed := inputfeed.Of(in)
	var held []input.Key
	for _, m := range modifierKeys {
		if chord.Mods&m.mod != 0 && !feed.RawDown(int(m.key)) {
			held = append(held, m.key)
		}
	}
	for _, k := range held {
		in.SetKey(k, true)
	}
	in.SetKey(chord.Key, true)
	in.SetKey(chord.Key, false)
	for _, k := range held {
		in.SetKey(k, false)
	}
}

// newMenu is an empty NSMenu titled title, which the caller hands on.
func newMenu(title string) unsafe.Pointer {
	t := C.CString(title)
	m := C.emberMenuNew(t)
	C.free(unsafe.Pointer(t))

	return m
}

func cBool(b bool) C.int {
	if b {
		return 1
	}
	return 0
}
