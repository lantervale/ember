//go:build darwin

package desktop

/*
#cgo CFLAGS: -x objective-c
#cgo LDFLAGS: -framework Cocoa -framework UniformTypeIdentifiers
#import <Cocoa/Cocoa.h>
#import <UniformTypeIdentifiers/UniformTypeIdentifiers.h>
#include <stdint.h>
#include <stdlib.h>

extern void emberDialogPath(uintptr_t dialog, char *path);
extern void emberDialogDone(uintptr_t dialog);

// emberFileTypes is the content types of extensions, one a line, those
// the system knows nothing of left out.
static NSArray<UTType *> *emberFileTypes(const char *extensions) {
	NSMutableArray<UTType *> *types = [NSMutableArray array];
	NSString *lines = [NSString stringWithUTF8String:extensions];
	for (NSString *ext in [lines componentsSeparatedByString:@"\n"]) {
		if ([ext length] == 0) {
			continue;
		}
		UTType *type = [UTType typeWithFilenameExtension:ext];
		if (type != nil) {
			[types addObject:type];
		}
	}
	return types;
}

// emberShowFileDialog shows an Open or a Save panel as a sheet on window,
// or on its own without one, and hands its answer to Go once the user
// gives it: the panel never runs a modal loop of its own.
static void emberShowFileDialog(
	void *window,
	uintptr_t dialog,
	int saving,
	int multiple,
	int folders,
	const char *extensions,
	const char *name,
	const char *dir
) {
	@autoreleasepool {
		NSSavePanel *panel;
		if (saving) {
			panel = [NSSavePanel savePanel];
		} else {
			NSOpenPanel *open = [NSOpenPanel openPanel];
			[open setAllowsMultipleSelection:multiple != 0];
			[open setCanChooseDirectories:folders != 0];
			[open setCanChooseFiles:folders == 0];
			panel = open;
		}

		NSArray<UTType *> *types = emberFileTypes(extensions);
		if ([types count] > 0) {
			[panel setAllowedContentTypes:types];
		}
		if (name[0] != 0) {
			[panel setNameFieldStringValue:[NSString stringWithUTF8String:name]];
		}
		if (dir[0] != 0) {
			NSString *path = [NSString stringWithUTF8String:dir];
			[panel setDirectoryURL:[NSURL fileURLWithPath:path isDirectory:YES]];
		}

		[panel retain];
		void (^answered)(NSModalResponse) = ^(NSModalResponse response) {
			if (response == NSModalResponseOK) {
				NSArray<NSURL *> *urls = saving ? @[[panel URL]] : [(NSOpenPanel *)panel URLs];
				for (NSURL *url in urls) {
					emberDialogPath(dialog, (char *)[[url path] UTF8String]);
				}
			}
			emberDialogDone(dialog);
			[panel release];
		};

		NSWindow *over = (NSWindow *)window;
		if (over != nil) {
			[panel beginSheetModalForWindow:over completionHandler:answered];
		} else {
			[panel beginWithCompletionHandler:answered];
		}
	}
}
*/
import "C"

import (
	"strings"
	"unsafe"

	"github.com/lantervale/ember/platform"
)

// shownDialog is a dialog AppKit shows, and the paths it has handed back
// so far.
type shownDialog struct {
	dialog *platform.FileDialog
	paths  []string
}

// shown is the dialogs AppKit shows, by the number they were given, until
// their completion handler runs.
var (
	shown     = map[uintptr]*shownDialog{} //nolint:gochecknoglobals // AppKit calls back with no state of ours
	lastShown uintptr                      //nolint:gochecknoglobals // the number of the last dialog shown
)

// ShowFileDialog shows d as a sheet on the window, answering it from
// AppKit's completion handler, called while the loop polls events. A
// capture or a hidden run shows nothing and answers no path at once.
func (n *native) ShowFileDialog(d *platform.FileDialog) {
	if n.scripted {
		d.Answer()
		return
	}

	lastShown++
	number := lastShown
	shown[number] = &shownDialog{dialog: d}

	extensions := C.CString(strings.Join(d.FileTypes(), "\n"))
	defer C.free(unsafe.Pointer(extensions))
	name := C.CString(d.SuggestedName())
	defer C.free(unsafe.Pointer(name))
	dir := C.CString(d.StartIn())
	defer C.free(unsafe.Pointer(dir))

	C.emberShowFileDialog(
		n.h.GetCocoaWindow(),
		C.uintptr_t(number),
		cFlag(d.Saving()),
		cFlag(d.Multiple()),
		cFlag(d.Folders()),
		extensions,
		name,
		dir,
	)
}

// cFlag is on as a C int.
func cFlag(on bool) C.int {
	if on {
		return 1
	}
	return 0
}

//export emberDialogPath
func emberDialogPath(number C.uintptr_t, path *C.char) {
	dialogPath(uintptr(number), C.GoString(path))
}

//export emberDialogDone
func emberDialogDone(number C.uintptr_t) {
	dialogDone(uintptr(number))
	wakeLoop()
}

// dialogPath notes path as one of the answer of the dialog shown as
// number.
func dialogPath(number uintptr, path string) {
	s, ok := shown[number]
	if !ok {
		return
	}
	s.paths = append(s.paths, path)
}

// dialogDone answers the dialog shown as number with the paths noted, and
// forgets it.
func dialogDone(number uintptr) {
	s, ok := shown[number]
	if !ok {
		return
	}
	delete(shown, number)
	s.dialog.Answer(s.paths...)
}
