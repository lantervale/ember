package desktop

/*
#cgo CFLAGS: -x objective-c
#cgo LDFLAGS: -framework Cocoa
#include <stdlib.h>
#import <Cocoa/Cocoa.h>

// EmberSelectedText is the text a pop-up menu opened over, in a text view
// that shows nothing and takes no event: AppKit makes its items on text,
// and shows what they open, for a view that holds it.
//
// whole is all the text selected, for Share and Services; the view itself
// holds its start alone when it is long, as it is laid out.
@interface EmberSelectedText : NSTextView
@property(copy) NSString *whole;
@end

@implementation EmberSelectedText
- (NSView *)hitTest:(NSPoint)point {
	return nil;
}

- (void)dealloc {
	[_whole release];
	[super dealloc];
}

- (BOOL)acceptsFirstResponder {
	return NO;
}

- (id)validRequestorForSendType:(NSPasteboardType)send returnType:(NSPasteboardType)back {
	if ([send isEqualToString:NSPasteboardTypeString] && [back length] == 0) {
		return self;
	}
	return [super validRequestorForSendType:send returnType:back];
}

- (BOOL)writeSelectionToPasteboard:(NSPasteboard *)board types:(NSArray<NSPasteboardType> *)types {
	[board clearContents];
	return [board setString:[self whole] forType:NSPasteboardTypeString];
}
@end

// The last menu's text and share picker outlive it: what its items open
// stands beside the one and is run by the other.
static EmberSelectedText *emberSelectedText;
static NSSharingServicePicker *emberSharePicker;

static NSEvent *emberRightClick(NSWindow *window, NSPoint at) {
	return [NSEvent mouseEventWithType:NSEventTypeRightMouseDown
	                          location:at
	                     modifierFlags:0
	                         timestamp:[[NSProcessInfo processInfo] systemUptime]
	                      windowNumber:[window windowNumber]
	                           context:nil
	                       eventNumber:0
	                        clickCount:1
	                          pressure:1];
}

// emberSelectText holds shown, the start of whole, all selected, in window,
// its first letter at x, y (points from the content's top-left), in place
// of the last menu's.
static void emberSelectText(void *w, const char *whole, const char *shown, double x, double y) {
	@autoreleasepool {
		static dispatch_once_t once;
		dispatch_once(&once, ^{
			[NSApp registerServicesMenuSendTypes:@[NSPasteboardTypeString] returnTypes:@[]];
		});
		[emberSelectedText removeFromSuperview];
		[emberSelectedText release];

		NSWindow *window = (NSWindow *)w;
		NSView *content = [window contentView];
		EmberSelectedText *view = [[EmberSelectedText alloc] initWithFrame:NSMakeRect(0, 0, 400, 20)];
		[view setEditable:NO];
		[view setDrawsBackground:NO];
		[view setAccessibilityElement:NO];
		[view setWhole:[NSString stringWithUTF8String:whole]];
		[view setString:[NSString stringWithUTF8String:shown]];
		[view setTextColor:[NSColor blackColor]];
		[view setAlphaValue:0];
		[view setSelectedTextAttributes:@{}];
		[view setSelectedRange:NSMakeRange(0, [[view string] length])];
		[content addSubview:view];

		NSRect letter = [view firstRectForCharacterRange:NSMakeRange(0, 1) actualRange:NULL];
		NSPoint middle = NSMakePoint(NSMidX(letter), NSMidY(letter));
		NSPoint stands = [content convertPoint:[window convertPointFromScreen:middle] fromView:nil];
		CGFloat top = [content isFlipped] ? y : [content bounds].size.height - y;
		[view setFrameOrigin:NSMakePoint(x - stands.x, top - stands.y)];
		emberSelectedText = view;
	}
}

// emberTextPoint is where the text's first letter stands in its window.
static NSPoint emberTextPoint(void) {
	NSRect letter = [emberSelectedText firstRectForCharacterRange:NSMakeRange(0, 1) actualRange:NULL];
	NSPoint middle = NSMakePoint(NSMidX(letter), NSMidY(letter));
	return [[emberSelectedText window] convertPointFromScreen:middle];
}

// emberAddTextItems puts the system's items on the text round menu's own.
// Before them, the first group of the menu AppKit gives a text view, its
// items on what the text says (Look Up, Translate): AppKit has no call for
// these alone, and they are told by where they stand, before the first
// separator and ahead of Cut and Copy. After them, Share.
static void emberAddTextItems(void *m) {
	@autoreleasepool {
		NSMenu *menu = (NSMenu *)m;
		NSEvent *click = emberRightClick([emberSelectedText window], emberTextPoint());
		NSMenu *theirs = [emberSelectedText menuForEvent:click];
		NSMutableArray<NSMenuItem *> *group = [NSMutableArray array];
		for (NSMenuItem *item in [theirs itemArray]) {
			SEL action = [item action];
			if ([item isSeparatorItem] || action == @selector(cut:) || action == @selector(copy:)) {
				break;
			}
			[group addObject:item];
		}

		BOOL own = [menu numberOfItems] > 0;
		NSInteger at = 0;
		for (NSMenuItem *item in group) {
			[theirs removeItem:item];
			[menu insertItem:item atIndex:at++];
		}
		if (own && at > 0) {
			[menu insertItem:[NSMenuItem separatorItem] atIndex:at];
		}
		if (@available(macOS 13.0, *)) {
			[emberSharePicker release];
			emberSharePicker = [[NSSharingServicePicker alloc] initWithItems:@[[emberSelectedText whole]]];
			if ([menu numberOfItems] > 0) {
				[menu addItem:[NSMenuItem separatorItem]];
			}
			[menu addItem:[emberSharePicker standardShareMenuItem]];
		}
	}
}

// emberPopUpOverText shows menu at the text as AppKit shows a text view's
// context menu, adding the user's Services, until it closes.
static void emberPopUpOverText(void *menu) {
	@autoreleasepool {
		NSEvent *click = emberRightClick([emberSelectedText window], emberTextPoint());
		[NSMenu popUpContextMenu:(NSMenu *)menu withEvent:click forView:emberSelectedText];
	}
}

static int emberMenuCount(void *menu) { return (int)[(NSMenu *)menu numberOfItems]; }

static char *emberMenuTitle(void *menu, int i) {
	@autoreleasepool {
		return strdup([[[(NSMenu *)menu itemAtIndex:i] title] UTF8String]);
	}
}

static int emberShownLength(void) { return (int)[[emberSelectedText string] length]; }

static int emberWholeLength(void) { return (int)[[emberSelectedText whole] length]; }

static int emberAccessibleChildren(void *window) {
	@autoreleasepool {
		NSView *content = [(NSWindow *)window contentView];
		return (int)[NSAccessibilityUnignoredChildren([content subviews]) count];
	}
}

static void emberMenuRelease(void *menu) { [(NSMenu *)menu release]; }
*/
import "C"

import (
	"strings"
	"unsafe"

	"github.com/lantervale/ember/geom"
)

// longestShown is how many characters of the text Look Up and Translate are
// given: AppKit lays out what the view holds before the menu opens, some
// tens of milliseconds for these and seconds for a page selected whole.
const longestShown = 50_000

// textForMenu is text as the system takes it: valid UTF-8 without a NUL,
// which would end it.
func textForMenu(text string) string {
	valid := strings.ToValidUTF8(text, "\uFFFD")

	return strings.ReplaceAll(valid, "\x00", "")
}

// startOf is the first n characters of text, all of it when shorter.
func startOf(text string, n int) string {
	seen := 0
	for i := range text {
		if seen == n {
			return text[:i]
		}
		seen++
	}

	return text
}

// menuOverText is the NSMenu of entries popped up at at in the Cocoa
// window, the system's items on text round them, and whether it has any:
// none over no text, nor over spaces alone.
func menuOverText(window unsafe.Pointer, entries []popEntry, text string, at geom.Vec2) (unsafe.Pointer, bool) {
	m := buildPopUp(entries)
	text = textForMenu(text)
	if strings.TrimSpace(text) == "" {
		return m, false
	}
	whole := C.CString(text)
	defer C.free(unsafe.Pointer(whole))
	shown := C.CString(startOf(text, longestShown))
	defer C.free(unsafe.Pointer(shown))
	C.emberSelectText(window, whole, shown, C.double(at.X), C.double(at.Y))
	C.emberAddTextItems(m)

	return m, true
}

// trackOverText shows the menu m over the text menuOverText held, until it
// closes.
func trackOverText(m unsafe.Pointer) { C.emberPopUpOverText(m) }

// selectedLengths are how long the text Look Up and Translate read and the
// one Share and Services take are, for a test.
func selectedLengths() (int, int) { return int(C.emberShownLength()), int(C.emberWholeLength()) }

// accessibleChildren is how many of the window's views VoiceOver is told
// of, for a test.
func accessibleChildren(window unsafe.Pointer) int { return int(C.emberAccessibleChildren(window)) }

// popUpTitles are the titles of the menu popUp would show, a separator's
// empty, for a test: AppKit shows none.
func popUpTitles(window unsafe.Pointer, entries []popEntry, text string, at geom.Vec2) []string {
	m, _ := menuOverText(window, entries, text, at)
	defer C.emberMenuRelease(m)
	titles := make([]string, 0, int(C.emberMenuCount(m)))
	for i := range int(C.emberMenuCount(m)) {
		title := C.emberMenuTitle(m, C.int(i))
		titles = append(titles, C.GoString(title))
		C.free(unsafe.Pointer(title))
	}

	return titles
}
