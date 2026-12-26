//go:build darwin

package desktop

/*
#cgo CFLAGS: -x objective-c
#cgo LDFLAGS: -framework Cocoa
#import <Cocoa/Cocoa.h>
#import <objc/runtime.h>
#include <stdint.h>
#include <stdlib.h>

extern void emberText(uintptr_t window, char *text);

// emberInsertText replaces GLFW's insertText:, which hands a character to
// the game only when the current event holds no Command key: the emoji
// picker, opened with Control+Command+Space, then inserted nothing.
static void emberInsertText(id self, SEL _cmd, id string, NSRange replacement) {
	NSString *s = [string isKindOfClass:[NSAttributedString class]] ? [string string] : string;
	NSEvent *e = [NSApp currentEvent];
	BOOL command = e != nil && [e type] == NSEventTypeKeyDown && ([e modifierFlags] & NSEventModifierFlagCommand);
	BOOL composing = [(id<NSTextInputClient>)self hasMarkedText];
	if (command && !composing) {
		return;
	}
	if (composing) {
		// what was composed is finished: this text takes its place
		[(id<NSTextInputClient>)self setMarkedText:@""
			selectedRange:NSMakeRange(0, 0)
			replacementRange:NSMakeRange(NSNotFound, 0)];
	}
	emberText((uintptr_t)[(NSView *)self window], (char *)[s UTF8String]);
}

static void emberListenText(void *nswindow) {
	@autoreleasepool {
		NSView *view = [(NSWindow *)nswindow contentView];
		Method m = class_getInstanceMethod(object_getClass(view), @selector(insertText:replacementRange:));
		if (m != NULL) {
			method_setImplementation(m, (IMP)emberInsertText);
		}
	}
}

static void emberInsert(void *nswindow, char *text) {
	@autoreleasepool {
		NSView *view = [(NSWindow *)nswindow contentView];
		[(id<NSTextInputClient>)view insertText:[NSString stringWithUTF8String:text]
			replacementRange:NSMakeRange(NSNotFound, 0)];
	}
}

// emberMakeCurrent has AppKit hand event over, as it does one of the person's.
static void emberMakeCurrent(NSEvent *event) {
	[NSApp postEvent:event atStart:YES];
	[NSApp nextEventMatchingMask:NSEventMaskFromType([event type])
		untilDate:nil
		inMode:NSDefaultRunLoopMode
		dequeue:YES];
}

static void emberInsertAtCommand(void *nswindow, char *text) {
	@autoreleasepool {
		NSInteger number = [(NSWindow *)nswindow windowNumber];
		NSEvent *key = [NSEvent keyEventWithType:NSEventTypeKeyDown
			location:NSZeroPoint
			modifierFlags:NSEventModifierFlagCommand
			timestamp:0
			windowNumber:number
			context:nil
			characters:@"s"
			charactersIgnoringModifiers:@"s"
			isARepeat:NO
			keyCode:1];
		NSEvent *after = [NSEvent otherEventWithType:NSEventTypeApplicationDefined
			location:NSZeroPoint
			modifierFlags:0
			timestamp:0
			windowNumber:number
			context:nil
			subtype:0
			data1:0
			data2:0];

		emberMakeCurrent(key);
		emberInsert(nswindow, text);
		emberMakeCurrent(after);
	}
}
*/
import "C"

import (
	"unsafe"

	"github.com/go-gl/glfw/v3.3/glfw"
	"github.com/lantervale/ember/input"
)

// typed is each window's input, by its NSWindow, for inserted text.
var typed = map[uintptr]*input.State{} //nolint:gochecknoglobals // AppKit calls back with no state of ours

// listenText has h's content view hand whole inserted strings, from typing,
// the emoji picker or the Character Viewer, to in.
func listenText(h *glfw.Window, in *input.State) {
	w := h.GetCocoaWindow()
	typed[uintptr(w)] = in
	C.emberListenText(w)
	listenComposition(h)
}

func forgetText(h *glfw.Window) { delete(typed, uintptr(h.GetCocoaWindow())) }

// insert sends text to h as the emoji picker does, for tests.
func insert(h *glfw.Window, text string) {
	cs := C.CString(text)
	defer C.free(unsafe.Pointer(cs))
	C.emberInsert(h.GetCocoaWindow(), cs)
}

//export emberText
func emberText(window C.uintptr_t, text *C.char) {
	if in := typed[uintptr(window)]; in != nil {
		addText(in, C.GoString(text))
		wakeLoop()
	}
}

// insertAtCommand is insert while a key is pressed with Command, for tests.
func insertAtCommand(h *glfw.Window, text string) {
	cs := C.CString(text)
	defer C.free(unsafe.Pointer(cs))
	C.emberInsertAtCommand(h.GetCocoaWindow(), cs)
}
