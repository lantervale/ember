//go:build darwin

package desktop

/*
#cgo CFLAGS: -x objective-c
#cgo LDFLAGS: -framework Cocoa -framework Carbon
#import <Carbon/Carbon.h>
#import <Cocoa/Cocoa.h>
#import <objc/runtime.h>
#include <stdint.h>
#include <stdlib.h>

extern void emberComposed(uintptr_t window, char *text, int from, int to);
extern void emberKept(uintptr_t window, char *text);
extern int emberCaret(uintptr_t window, double *x, double *y, double *w, double *h);

// GLFW's own methods, which ember's call.
static void (*emberGLFWKeyDown)(id, SEL, NSEvent *);
static void (*emberGLFWSetMarked)(id, SEL, id, NSRange, NSRange);
static void (*emberGLFWUnmark)(id, SEL);

// emberSystemInterpret is what GLFW's view inherits, which hands keys to the input method.
// It is NSView's: NSResponder's types nothing.
static void (*emberSystemInterpret)(id, SEL, NSArray<NSEvent *> *);

// emberCommanded is set when the key being read asks for a command, such as a new line,
// and emberUninterpreted while a key goes to the game alone.
static BOOL emberCommanded = NO;
static BOOL emberUninterpreted = NO;

static uintptr_t emberWindowOf(id view) {
	return (uintptr_t)[(NSView *)view window];
}

// emberKeyDown keeps a key from the game while text is composed: it is the input
// method's, but for one that ends the composition and asks for something too, as an arrow
// after a dead key does.
static void emberKeyDown(id self, SEL _cmd, NSEvent *event) {
	if (![(id<NSTextInputClient>)self hasMarkedText]) {
		emberGLFWKeyDown(self, _cmd, event);
		return;
	}

	emberCommanded = NO;
	[(NSView *)self interpretKeyEvents:@[event]];
	if (!emberCommanded || [(id<NSTextInputClient>)self hasMarkedText]) {
		return;
	}

	emberUninterpreted = YES;
	emberGLFWKeyDown(self, _cmd, event);
	emberUninterpreted = NO;
}

static void emberInterpret(id self, SEL _cmd, NSArray<NSEvent *> *events) {
	if (emberUninterpreted) {
		return;
	}
	emberSystemInterpret(self, _cmd, events);
}

static void emberCommand(id self, SEL _cmd, SEL command) {
	if (command != @selector(noop:)) {
		emberCommanded = YES;
	}
}

// emberConverted is the part of s being converted: what is selected in it, else what is
// underlined thick, as the input methods of macOS show it, else the caret.
static NSRange emberConverted(id s, NSRange selected) {
	if (selected.length > 0 || ![s isKindOfClass:[NSAttributedString class]]) {
		return selected;
	}

	__block NSRange thick = NSMakeRange(NSNotFound, 0);
	[(NSAttributedString *)s enumerateAttribute:NSUnderlineStyleAttributeName
		inRange:NSMakeRange(0, [s length])
		options:0
		usingBlock:^(id style, NSRange range, BOOL *stop) {
			if (([style integerValue] & 0x0f) == NSUnderlineStyleThick) {
				thick = range;
				*stop = YES;
			}
		}];

	return thick.location == NSNotFound ? selected : thick;
}

static void emberSetMarked(id self, SEL _cmd, id string, NSRange selected, NSRange replacement) {
	emberGLFWSetMarked(self, _cmd, string, selected, replacement);

	BOOL attributed = [string isKindOfClass:[NSAttributedString class]];
	NSString *text = attributed ? [string string] : string;
	NSRange part = emberConverted(string, selected);
	if (part.location == NSNotFound) {
		part = NSMakeRange([text length], 0);
	}
	emberComposed(emberWindowOf(self), (char *)[text UTF8String], (int)part.location, (int)NSMaxRange(part));
}

// emberUnmark ends the composition with its text as it stands, as AppKit asks when the
// person takes another input method.
static void emberUnmark(id self, SEL _cmd) {
	NSString *text = nil;
	NSMutableAttributedString *marked = nil;
	object_getInstanceVariable(self, "markedText", (void **)&marked);
	if ([marked length] > 0) {
		text = [[[marked string] copy] autorelease];
	}
	emberGLFWUnmark(self, _cmd);

	if (text != nil) {
		emberKept(emberWindowOf(self), (char *)[text UTF8String]);
	}
}

// emberMarkedAttributes asks the input methods for the underlines emberConverted reads.
static NSArray *emberMarkedAttributes(id self, SEL _cmd) {
	return @[NSUnderlineStyleAttributeName];
}

// emberFirstRect puts the input method's list of candidates at the caret, else at the
// window's bottom left corner.
static NSRect emberFirstRect(id self, SEL _cmd, NSRange range, NSRangePointer actual) {
	NSView *view = self;
	double x = 0, y = 0, w = 0, h = 0;
	NSRect at = NSZeroRect;
	if (emberCaret(emberWindowOf(self), &x, &y, &w, &h)) {
		at = NSMakeRect(x, [view bounds].size.height - y - h, w, h);
	}

	return [[view window] convertRectToScreen:[view convertRect:at toView:nil]];
}

static IMP emberReplace(Class view, SEL name, IMP with) {
	Method method = class_getInstanceMethod(view, name);
	return method_setImplementation(method, with);
}

// emberListenComposition replaces what GLFW's view does with text being composed, once
// for all the windows, whose views are of one class.
static void emberListenComposition(void *nswindow) {
	if (emberGLFWKeyDown != NULL) {
		return;
	}

	@autoreleasepool {
		Class view = object_getClass([(NSWindow *)nswindow contentView]);
		SEL marks = @selector(setMarkedText:selectedRange:replacementRange:);
		SEL places = @selector(firstRectForCharacterRange:actualRange:);
		emberGLFWKeyDown = (void (*)(id, SEL, NSEvent *))emberReplace(view, @selector(keyDown:), (IMP)emberKeyDown);
		emberGLFWSetMarked = (void (*)(id, SEL, id, NSRange, NSRange))emberReplace(view, marks, (IMP)emberSetMarked);
		emberGLFWUnmark = (void (*)(id, SEL))emberReplace(view, @selector(unmarkText), (IMP)emberUnmark);
		emberReplace(view, @selector(doCommandBySelector:), (IMP)emberCommand);
		emberReplace(view, @selector(validAttributesForMarkedText), (IMP)emberMarkedAttributes);
		emberReplace(view, places, (IMP)emberFirstRect);

		SEL interprets = @selector(interpretKeyEvents:);
		emberSystemInterpret = (void (*)(id, SEL, NSArray<NSEvent *> *))class_getMethodImplementation(view, interprets);
		class_addMethod(view, interprets, (IMP)emberInterpret, "v@:@");
	}
}

// emberDiscard has the input method and GLFW forget the text being composed.
static void emberDiscard(uintptr_t window) {
	@autoreleasepool {
		NSView *view = [(NSWindow *)window contentView];
		emberGLFWUnmark(view, @selector(unmarkText));
		[[view inputContext] discardMarkedText];
	}
}

static void emberMark(void *nswindow, char *text, int from, int length, int thickFrom, int thickLength) {
	@autoreleasepool {
		id view = [(NSWindow *)nswindow contentView];
		NSString *s = [NSString stringWithUTF8String:text];
		NSMutableAttributedString *marked = [[[NSMutableAttributedString alloc] initWithString:s] autorelease];
		[marked addAttribute:NSUnderlineStyleAttributeName
			value:@(NSUnderlineStyleThick)
			range:NSMakeRange(thickFrom, thickLength)];
		[view setMarkedText:marked
			selectedRange:NSMakeRange(from, length)
			replacementRange:NSMakeRange(NSNotFound, 0)];
	}
}

static void emberUnmarkView(void *nswindow) {
	@autoreleasepool {
		[(id<NSTextInputClient>)[(NSWindow *)nswindow contentView] unmarkText];
	}
}

static int emberMarking(void *nswindow) {
	return [(id<NSTextInputClient>)[(NSWindow *)nswindow contentView] hasMarkedText];
}

static void emberPress(void *nswindow, unsigned short code, char *characters) {
	@autoreleasepool {
		NSWindow *window = nswindow;
		NSEvent *event = [NSEvent keyEventWithType:NSEventTypeKeyDown
			location:NSZeroPoint
			modifierFlags:0
			timestamp:[[NSProcessInfo processInfo] systemUptime]
			windowNumber:[window windowNumber]
			context:nil
			characters:[NSString stringWithUTF8String:characters]
			charactersIgnoringModifiers:[NSString stringWithUTF8String:characters]
			isARepeat:NO
			keyCode:code];
		[window sendEvent:event];
	}
}

// emberDeadKey is the code of a key that starts an accent on the keyboard's layout, pressed
// with Option if option is set, -1 where it has none.
static int emberDeadKey(int option) {
	TISInputSourceRef source = TISCopyCurrentKeyboardLayoutInputSource();
	CFDataRef data = TISGetInputSourceProperty(source, kTISPropertyUnicodeKeyLayoutData);
	UInt32 modifiers = option ? (optionKey >> 8) & 0xff : 0;
	int found = -1;
	for (UInt16 code = 0; data != NULL && code < kVK_Delete && found < 0; code++) {
		UInt32 dead = 0;
		UniCharCount length = 0;
		UniChar text[4];
		UCKeyTranslate((const UCKeyboardLayout *)CFDataGetBytePtr(data), code, kUCKeyActionDown, modifiers,
			LMGetKbdType(), 0, &dead, 4, &length, text);
		if (dead != 0) {
			found = code;
		}
	}
	CFRelease(source);

	return found;
}

// emberPressForInput presses a key as the keyboard does, with the character left to the
// system, for a view the input method listens to though its window is not the active one.
static void emberPressForInput(void *nswindow, unsigned short code, int option) {
	@autoreleasepool {
		NSWindow *window = nswindow;
		CGEventRef key = CGEventCreateKeyboardEvent(NULL, code, true);
		CGEventSetFlags(key, option ? kCGEventFlagMaskAlternate : 0);

		[[[window contentView] inputContext] activate];
		[[window contentView] keyDown:[NSEvent eventWithCGEvent:key]];
		CFRelease(key);
	}
}

// emberFinishing stands for an input method that a key makes finish its text, then asks for
// a move to the left.
static void emberFinishing(id self, SEL _cmd, NSArray<NSEvent *> *events) {
	[(id<NSTextInputClient>)self insertText:@"´" replacementRange:NSMakeRange(NSNotFound, 0)];
	[(id<NSTextInputClient>)self doCommandBySelector:@selector(moveLeft:)];
}

static void emberPressFinishing(void *nswindow, unsigned short code) {
	void (*system)(id, SEL, NSArray<NSEvent *> *) = emberSystemInterpret;
	emberSystemInterpret = emberFinishing;
	emberPress(nswindow, code, "");
	emberSystemInterpret = system;
}

// emberFirstRectOf is where the candidates go, from the content's top left corner.
static NSRect emberFirstRectOf(void *nswindow) {
	NSWindow *window = nswindow;
	NSView *view = [window contentView];
	NSRect at = [(id<NSTextInputClient>)view firstRectForCharacterRange:NSMakeRange(0, 0) actualRange:NULL];
	at = [view convertRect:[window convertRectFromScreen:at] fromView:nil];
	at.origin.y = [view bounds].size.height - NSMaxY(at);

	return at;
}
*/
import "C"

import (
	"unicode/utf16"
	"unsafe"

	"github.com/go-gl/glfw/v3.3/glfw"
	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/input"
	"github.com/lantervale/ember/internal/inputfeed"
)

// listenComposition has h's content view tell what an input method composes, for the
// windows listenText knows.
func listenComposition(h *glfw.Window) { C.emberListenComposition(h.GetCocoaWindow()) }

// dropCompositions has the system forget each composition a text field let go of since
// the last events.
func dropCompositions() {
	for window, in := range typed {
		if inputfeed.Of(in).CompositionDropped() {
			C.emberDiscard(C.uintptr_t(window))
		}
	}
}

//export emberComposed
func emberComposed(window C.uintptr_t, text *C.char, from, to C.int) {
	in := typed[uintptr(window)]
	if in == nil {
		return
	}

	composed := C.GoString(text)
	composition := input.Composition{
		Text: composed,
		From: charactersIn(composed, int(from)),
		To:   charactersIn(composed, int(to)),
	}
	in.SetComposition(composition)
	wakeLoop()
}

// emberKept types the text a composition ended with, as it stood.
//
//export emberKept
func emberKept(window C.uintptr_t, text *C.char) {
	in := typed[uintptr(window)]
	if in == nil {
		return
	}

	in.SetComposition(input.Composition{})
	addText(in, C.GoString(text))
	wakeLoop()
}

//export emberCaret
func emberCaret(window C.uintptr_t, x, y, w, h *C.double) C.int {
	in := typed[uintptr(window)]
	if in == nil {
		return 0
	}
	caret, writing := inputfeed.Of(in).TextCaret()
	if !writing {
		return 0
	}

	*x, *y = C.double(caret.X), C.double(caret.Y)
	*w, *h = C.double(caret.W), C.double(caret.H)

	return 1
}

// charactersIn is how many characters of text its first units take, counted in UTF-16 as
// AppKit does.
func charactersIn(text string, units int) int {
	count := 0
	for _, r := range text {
		units -= utf16.RuneLen(r)
		if units < 0 {
			break
		}
		count++
	}

	return count
}

// compose has h's view told of text being composed, as an input method tells it, for the
// tests: selected and thick are the part selected and the part underlined thick, from a
// place and so many UTF-16 units long.
func compose(h *glfw.Window, text string, selected, thick [2]int) {
	cs := C.CString(text)
	defer C.free(unsafe.Pointer(cs))
	C.emberMark(
		h.GetCocoaWindow(),
		cs,
		C.int(selected[0]),
		C.int(selected[1]),
		C.int(thick[0]),
		C.int(thick[1]),
	)
}

// endComposition ends h's composition as a change of input method does, for the tests.
func endComposition(h *glfw.Window) { C.emberUnmarkView(h.GetCocoaWindow()) }

// composing reports whether AppKit holds text being composed in h, for the tests.
func composing(h *glfw.Window) bool { return C.emberMarking(h.GetCocoaWindow()) != 0 }

// pressKey sends h's view the key of code, which types text, as AppKit does, for the tests.
func pressKey(h *glfw.Window, code int, text string) {
	cs := C.CString(text)
	defer C.free(unsafe.Pointer(cs))
	C.emberPress(h.GetCocoaWindow(), C.ushort(code), cs)
}

// pressDeadKey presses in h a key that starts an accent on the keyboard's layout, with
// Option where only that has one, for the tests. It reports whether there is one.
func pressDeadKey(h *glfw.Window) bool {
	for option := range 2 {
		code := C.emberDeadKey(C.int(option))
		if code >= 0 {
			C.emberPressForInput(h.GetCocoaWindow(), C.ushort(code), C.int(option))
			return true
		}
	}

	return false
}

// pressForInput presses the key of code in h as the keyboard does, for the tests.
func pressForInput(h *glfw.Window, code int) {
	C.emberPressForInput(h.GetCocoaWindow(), C.ushort(code), 0)
}

// pressFinishing is pressKey with an input method that finishes an accent at the key and
// asks for a move to the left, for the tests.
func pressFinishing(h *glfw.Window, code int) {
	C.emberPressFinishing(h.GetCocoaWindow(), C.ushort(code))
}

// candidatesAt is where the list of candidates goes in h, for the tests.
func candidatesAt(h *glfw.Window) geom.Rect {
	at := C.emberFirstRectOf(h.GetCocoaWindow())

	return geom.Rect{
		X: float32(at.origin.x),
		Y: float32(at.origin.y),
		W: float32(at.size.width),
		H: float32(at.size.height),
	}
}
