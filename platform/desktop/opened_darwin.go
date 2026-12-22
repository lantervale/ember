//go:build darwin

package desktop

/*
#cgo CFLAGS: -x objective-c
#cgo LDFLAGS: -framework Cocoa
#import <Cocoa/Cocoa.h>
#import <objc/runtime.h>

extern void emberOpenedFile(char *path);
extern void emberOpenedLink(char *url);

// emberOpenURLs is application:openURLs:, which AppKit calls for the
// files and links the system hands the program, those it was launched
// with included. GLFW 3.3 has no callback for either.
static void emberOpenURLs(id self, SEL cmd, NSApplication *app, NSArray<NSURL *> *urls) {
	for (NSURL *url in urls) {
		if ([url isFileURL]) {
			emberOpenedFile((char *)[[url path] UTF8String]);
		} else {
			emberOpenedLink((char *)[[url absoluteString] UTF8String]);
		}
	}
}

// emberWatchOpened teaches GLFW's application delegate application:openURLs:,
// before AppKit finishes launching, so the files and links the program is
// launched with reach it too.
static void emberWatchOpened(void) {
	@autoreleasepool {
		id delegate = [NSApp delegate];
		if (delegate == nil) {
			return;
		}
		Class c = [delegate class];
		BOOL added = class_addMethod(
			c,
			@selector(application:openURLs:),
			(IMP)emberOpenURLs,
			"v@:@@"
		);
		if (!added) {
			return;
		}
		// AppKit asks a delegate what it answers to when it is set.
		[NSApp setDelegate:nil];
		[NSApp setDelegate:delegate];
	}
}

// The C side ends here.
*/
import "C"

// watchOpened has the files and links the system hands the program queue
// in systemOpens. Run after glfw.Init, before the first window, which
// finishes AppKit's launch.
func watchOpened() { C.emberWatchOpened() }

//export emberOpenedFile
func emberOpenedFile(path *C.char) {
	systemOpens.file(C.GoString(path))
	wakeLoop()
}

//export emberOpenedLink
func emberOpenedLink(url *C.char) {
	systemOpens.link(C.GoString(url))
	wakeLoop()
}
