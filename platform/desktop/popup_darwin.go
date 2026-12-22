package desktop

/*
#cgo CFLAGS: -x objective-c
#cgo LDFLAGS: -framework Cocoa
#include <stdlib.h>
#import <Cocoa/Cocoa.h>

extern void emberWakeLoop(void);

static long emberPopChosenTag = -1;

@interface EmberPopTarget : NSObject
- (void)emberPopChosen:(NSMenuItem *)sender;
@end

@implementation EmberPopTarget
- (void)emberPopChosen:(NSMenuItem *)sender {
	emberPopChosenTag = [sender tag];
	emberWakeLoop();
}
@end

static EmberPopTarget *emberPopTarget;

static void *emberPopMenuNew(void) {
	@autoreleasepool {
		NSMenu *m = [[NSMenu alloc] initWithTitle:@""];
		[m setAutoenablesItems:NO];
		return m;
	}
}

static void emberPopAddSeparator(void *menu) {
	@autoreleasepool {
		[(NSMenu *)menu addItem:[NSMenuItem separatorItem]];
	}
}

static void emberPopAddItem(void *menu, const char *title, const char *key, unsigned long mods, long tag,
	int disabled, int checked, const void *icon, int iconSize, void *submenu) {
	@autoreleasepool {
		if (!emberPopTarget) {
			emberPopTarget = [[EmberPopTarget alloc] init];
		}
		NSString *t = [NSString stringWithUTF8String:title];
		NSString *k = [NSString stringWithUTF8String:key];
		NSMenuItem *it = [[NSMenuItem alloc] initWithTitle:t action:nil keyEquivalent:k];
		[it setKeyEquivalentModifierMask:mods];
		[it setTag:tag];
		[it setEnabled:!disabled];
		[it setState:checked ? NSControlStateValueOn : NSControlStateValueOff];
		if (icon != NULL && iconSize > 0) {
			NSData *data = [NSData dataWithBytes:icon length:iconSize];
			NSImage *img = [[NSImage alloc] initWithData:data];
			[img setSize:NSMakeSize(16, 16)];
			[it setImage:img];
			[img release];
		}
		if (submenu != NULL) {
			[it setSubmenu:(NSMenu *)submenu];
			[(NSMenu *)submenu release];
		} else {
			[it setTarget:emberPopTarget];
			[it setAction:@selector(emberPopChosen:)];
		}
		[(NSMenu *)menu addItem:it];
		[it release];
	}
}

static void emberPopBegin(void) { emberPopChosenTag = -1; }

// emberPopTake releases menu, closed, and gives the tag of the item
// chosen, -1 for none.
static long emberPopTake(void *menu) {
	[(NSMenu *)menu release];
	long tag = emberPopChosenTag;
	emberPopChosenTag = -1;
	return tag;
}

// emberPopUp shows menu over window's content at x, y (points from the
// top-left), runs AppKit's menu loop until it closes, and gives the tag
// of the item chosen, -1 for none.
static long emberPopUp(void *menu, void *window, double x, double y) {
	@autoreleasepool {
		emberPopBegin();
		NSView *view = [(NSWindow *)window contentView];
		CGFloat top = [view isFlipped] ? y : [view bounds].size.height - y;
		[(NSMenu *)menu popUpMenuPositioningItem:nil atLocation:NSMakePoint(x, top) inView:view];
		return emberPopTake(menu);
	}
}

// emberFeignPopChosen chooses the pop-up item of tag as AppKit does, for
// a test, and gives back the tag noted.
static long emberFeignPopChosen(long tag) {
	@autoreleasepool {
		EmberPopTarget *target = [[EmberPopTarget alloc] init];
		NSMenuItem *it = [[NSMenuItem alloc] initWithTitle:@"" action:nil keyEquivalent:@""];
		[it setTag:tag];
		[target emberPopChosen:it];
		[it release];
		[target release];
		long noted = emberPopChosenTag;
		emberPopChosenTag = -1;
		return noted;
	}
}

static unsigned long emberModifiersNow(void) { return (unsigned long)[NSEvent modifierFlags]; }

static unsigned long emberButtonsNow(void) { return (unsigned long)[NSEvent pressedMouseButtons]; }
*/
import "C"

import (
	"unsafe"

	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/input"
)

// canPopUp is true: AppKit pops up an NSMenu where ember asks.
const canPopUp = true

// popUp shows entries as an NSMenu at at in the window, with the system's
// items on text when there is one, and gives the tag of the item chosen,
// -1 for none and for one of the system's, which AppKit carries out.
func (n *native) popUp(entries []popEntry, at geom.Vec2, text string) int {
	window := n.h.GetCocoaWindow()
	m, over := menuOverText(window, entries, text, at)
	if over {
		C.emberPopBegin()
		trackOverText(m)

		return int(C.emberPopTake(m))
	}
	tag := C.emberPopUp(m, window, C.double(at.X), C.double(at.Y))

	return int(tag)
}

// buildPopUp is an NSMenu of entries, for the caller to release.
func buildPopUp(entries []popEntry) unsafe.Pointer {
	m := C.emberPopMenuNew()
	for _, e := range entries {
		if e.separator {
			C.emberPopAddSeparator(m)
			continue
		}
		addPopUpItem(m, e)
	}

	return m
}

func addPopUpItem(m unsafe.Pointer, e popEntry) {
	var sub unsafe.Pointer
	if e.submenu != nil {
		sub = buildPopUp(e.submenu)
	}
	title := C.CString(e.title)
	key := C.CString(e.key)
	var icon unsafe.Pointer
	if len(e.icon) > 0 {
		icon = C.CBytes(e.icon)
	}
	C.emberPopAddItem(
		m,
		title,
		key,
		C.ulong(e.mods),
		C.long(e.tag),
		cBool(e.disabled),
		cBool(e.checked),
		icon,
		C.int(len(e.icon)),
		sub,
	)
	C.free(unsafe.Pointer(title))
	C.free(unsafe.Pointer(key))
	if icon != nil {
		C.free(icon)
	}
}

// feignPopChosen chooses the pop-up item of tag as AppKit does, and gives
// back the tag the menu noted.
func feignPopChosen(tag int) int { return int(C.emberFeignPopChosen(C.long(tag))) }

// modifierMasks are each modifier key's NSEventModifierFlags bit.
//
//nolint:gochecknoglobals,exhaustive // lookup table of the modifier keys only
var modifierMasks = map[input.Key]uint{
	input.KeyLeftShift:    shiftMask,
	input.KeyRightShift:   shiftMask,
	input.KeyLeftControl:  controlMask,
	input.KeyRightControl: controlMask,
	input.KeyLeftAlt:      optionMask,
	input.KeyRightAlt:     optionMask,
	input.KeyLeftSuper:    commandMask,
	input.KeyRightSuper:   commandMask,
}

// heldNow reports whether the modifier k is held now, as AppKit knows it.
func heldNow(k input.Key) bool {
	mask, ok := modifierMasks[k]

	return ok && uint(C.emberModifiersNow())&mask != 0
}

// buttonDownNow reports whether the mouse button b is down now.
func buttonDownNow(b input.MouseButton) bool {
	return uint(C.emberButtonsNow())&(1<<uint(b)) != 0
}
