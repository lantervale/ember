//go:build darwin

package desktop

/*
#cgo CFLAGS: -x objective-c
#cgo LDFLAGS: -framework Cocoa
#import <Cocoa/Cocoa.h>
#import <objc/runtime.h>
#include <stdlib.h>

// The tags of the tray and Dock items chosen since ember last took them.
static long emberShellChosenTags[64];
static int emberShellChosenCount;

extern void emberWakeLoop(void);

@interface EmberShellTarget : NSObject
- (void)emberShellChosen:(NSMenuItem *)sender;
@end

@implementation EmberShellTarget
- (void)emberShellChosen:(NSMenuItem *)sender {
	if (emberShellChosenCount < 64) {
		emberShellChosenTags[emberShellChosenCount++] = [sender tag];
	}
	emberWakeLoop();
}
@end

// emberFeignShellChosen chooses the tray's or the Dock's item of tag as
// AppKit does, for a test.
static void emberFeignShellChosen(long tag) {
	@autoreleasepool {
		EmberShellTarget *target = [[EmberShellTarget alloc] init];
		NSMenuItem *it = [[NSMenuItem alloc] initWithTitle:@"" action:nil keyEquivalent:@""];
		[it setTag:tag];
		[target emberShellChosen:it];
		[it release];
		[target release];
	}
}

static EmberShellTarget *emberShellTarget;
static NSMutableDictionary<NSNumber *, NSStatusItem *> *emberTrays;
static NSMenu *emberDockMenu;

// emberRetarget sends menu's items of ember's own to the shell's target,
// their tags raised by offset, so neither the menu bar nor another of
// these menus takes their choices.
static void emberRetarget(NSMenu *menu, long offset) {
	if (!emberShellTarget) {
		emberShellTarget = [[EmberShellTarget alloc] init];
	}
	for (NSMenuItem *it in [menu itemArray]) {
		if ([it submenu]) {
			emberRetarget([it submenu], offset);
			continue;
		}
		if ([it action] == @selector(emberChosen:)) {
			[it setTarget:emberShellTarget];
			[it setAction:@selector(emberShellChosen:)];
			[it setTag:[it tag] + offset];
		}
	}
}

// emberTrayShow shows the tray id: its icon from PNG bytes (none when
// size is 0), drawn by its alpha when template, its title, its tooltip,
// and menu, which it takes, or none.
static void emberTrayShow(long id, const void *png, int size, int template, const char *title,
		const char *tooltip, void *menu, long offset) {
	@autoreleasepool {
		if (!emberTrays) {
			emberTrays = [[NSMutableDictionary alloc] init];
		}
		NSNumber *key = @(id);
		NSStatusItem *item = emberTrays[key];
		if (!item) {
			item = [[NSStatusBar systemStatusBar] statusItemWithLength:NSVariableStatusItemLength];
			emberTrays[key] = item;
		}
		NSImage *image = nil;
		if (size > 0) {
			image = [[[NSImage alloc] initWithData:[NSData dataWithBytes:png length:size]] autorelease];
			NSSize s = [image size];
			CGFloat height = 18;
			if (s.height > 0) {
				[image setSize:NSMakeSize(s.width * height / s.height, height)];
			}
			[image setTemplate:template != 0];
		}
		NSStatusBarButton *button = [item button];
		[button setImage:image];
		[button setImagePosition:NSImageLeft];
		[button setTitle:[NSString stringWithUTF8String:title]];
		[button setToolTip:tooltip[0] ? [NSString stringWithUTF8String:tooltip] : nil];
		if (menu) {
			emberRetarget((NSMenu *)menu, offset);
		}
		[item setMenu:(NSMenu *)menu];
		if (menu) {
			[(NSMenu *)menu release];
		}
	}
}

static void emberTrayRemove(long id) {
	@autoreleasepool {
		NSNumber *key = @(id);
		NSStatusItem *item = emberTrays[key];
		if (item) {
			[[NSStatusBar systemStatusBar] removeStatusItem:item];
			[emberTrays removeObjectForKey:key];
		}
	}
}

static void emberSetBadge(const char *text) {
	@autoreleasepool {
		NSString *label = text[0] ? [NSString stringWithUTF8String:text] : nil;
		[[NSApp dockTile] setBadgeLabel:label];
	}
}

static void emberRequestAttention(void) {
	@autoreleasepool {
		[NSApp requestUserAttention:NSInformationalRequest];
	}
}

static NSMenu *emberDockMenuOf(id self, SEL cmd, NSApplication *app) { return emberDockMenu; }

// emberSetDockMenu puts menu, which it takes, on the Dock icon, nil for
// none: AppKit asks the app's delegate for it, which GLFW's doesn't
// answer, so the answer is added to it once.
static void emberSetDockMenu(void *menu, long offset) {
	@autoreleasepool {
		static int answered;
		id delegate = [NSApp delegate];
		if (!answered && delegate) {
			class_addMethod([delegate class], @selector(applicationDockMenu:), (IMP)emberDockMenuOf, "@@:@");
			[NSApp setDelegate:nil];
			[NSApp setDelegate:delegate];
			answered = 1;
		}
		if (menu) {
			emberRetarget((NSMenu *)menu, offset);
		}
		[emberDockMenu release];
		emberDockMenu = (NSMenu *)menu;
	}
}

static long emberShellTakeChosen(void) {
	if (emberShellChosenCount == 0) {
		return -1;
	}
	long tag = emberShellChosenTags[0];
	memmove(emberShellChosenTags, emberShellChosenTags + 1, sizeof(long) * (emberShellChosenCount - 1));
	emberShellChosenCount--;
	return tag;
}

// The C side ends here.
*/
import "C"

import (
	"bytes"
	"image/png"
	"unsafe"

	"github.com/lantervale/ember/platform"
	"github.com/lantervale/ember/platform/menu"
)

// menuSpan is how many items one tray or Dock menu may hold: a chosen
// item's tag is its menu's owner times the span, plus its place.
const menuSpan = 1 << 16

// dockOwner is the Dock menu's owner; the trays are numbered after it.
const dockOwner = 0

// darwinShell is AppKit's status bar and Dock, the menus of each built as
// the menu bar's are, by owner.
type darwinShell struct {
	owners map[uint64]int
	menus  map[int]*macMenus
	next   int
}

func systemShell() shellSystem {
	return &darwinShell{
		owners: map[uint64]int{},
		menus:  map[int]*macMenus{},
		next:   dockOwner + 1,
	}
}

func (s *darwinShell) showTray(id uint64, t *platform.Tray) {
	owner, ok := s.owners[id]
	if !ok {
		owner = s.next
		s.owners[id] = owner
		s.next++
	}

	icon := pngOf(t)
	var pixels unsafe.Pointer
	if len(icon) > 0 {
		pixels = C.CBytes(icon)
		defer C.free(pixels)
	}

	title := C.CString(t.Title())
	defer C.free(unsafe.Pointer(title))
	tooltip := C.CString(t.Tooltip())
	defer C.free(unsafe.Pointer(tooltip))

	C.emberTrayShow(
		C.long(id),
		pixels,
		C.int(len(icon)),
		cBool(t.Template()),
		title,
		tooltip,
		s.build(owner, t.Menu()),
		C.long(owner*menuSpan),
	)
}

func (s *darwinShell) removeTray(id uint64) {
	C.emberTrayRemove(C.long(id))
	delete(s.menus, s.owners[id])
	delete(s.owners, id)
}

func (*darwinShell) setBadge(text string) {
	label := C.CString(text)
	C.emberSetBadge(label)
	C.free(unsafe.Pointer(label))
}

func (*darwinShell) requestAttention() { C.emberRequestAttention() }

func (s *darwinShell) setDockMenu(m *menu.Menu) {
	C.emberSetDockMenu(s.build(dockOwner, m), C.long(dockOwner*menuSpan))
}

// feignShellChosen chooses the tray's or the Dock's item of tag as AppKit
// does when it is clicked.
func feignShellChosen(tag int) { C.emberFeignShellChosen(C.long(tag)) }

func (s *darwinShell) takeChosen() []*menu.Item {
	var items []*menu.Item

	for tag := C.emberShellTakeChosen(); tag >= 0; tag = C.emberShellTakeChosen() {
		if item, ok := s.itemOf(int(tag)); ok {
			items = append(items, item)
		}
	}

	return items
}

// build is an NSMenu of m's items for owner, which the C side takes; nil
// for no menu.
func (s *darwinShell) build(owner int, m *menu.Menu) unsafe.Pointer {
	if m == nil {
		delete(s.menus, owner)
		return nil
	}

	built := &macMenus{}
	s.menus[owner] = built

	return built.menuOf(m.Title(), entriesOf(m.Items()))
}

// itemOf is the model item of a chosen tag, false for one no menu holds
// now.
func (s *darwinShell) itemOf(tag int) (*menu.Item, bool) {
	built, ok := s.menus[tag/menuSpan]
	place := tag % menuSpan
	if !ok || place >= len(built.tags) || built.tags[place].item == nil {
		return nil, false
	}

	return built.tags[place].item, true
}

// pngOf is the tray's icon as PNG, nil for none.
func pngOf(t *platform.Tray) []byte {
	if t.Icon() == nil {
		return nil
	}

	var out bytes.Buffer
	if err := png.Encode(&out, t.Icon()); err != nil {
		return nil
	}

	return out.Bytes()
}
