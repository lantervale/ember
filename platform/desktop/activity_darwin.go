package desktop

/*
#cgo CFLAGS: -x objective-c
#cgo LDFLAGS: -framework Foundation

#import <Foundation/Foundation.h>

// macOS slows a program that shows nothing on the screen: about half a
// minute after it started, its threads run at the lowest priority. One that
// declares an activity keeps its own. The machine may still go to sleep.
static void *emberBeginActivity(const char *reason) {
	@autoreleasepool {
		NSString *why = [NSString stringWithUTF8String:reason];
		NSActivityOptions options = NSActivityUserInitiatedAllowingIdleSystemSleep | NSActivityLatencyCritical;
		id activity = [[NSProcessInfo processInfo] beginActivityWithOptions:options reason:why];
		return (void *)CFBridgingRetain(activity);
	}
}

static void emberEndActivity(void *activity) {
	@autoreleasepool {
		[[NSProcessInfo processInfo] endActivity:(id)CFBridgingRelease(activity)];
	}
}

// The C side ends here.
*/
import "C"

import "unsafe"

// beginActivity has macOS run the program at its own priority until what it answers is
// called, though no window of it is seen.
func beginActivity(reason string) func() {
	why := C.CString(reason)
	activity := C.emberBeginActivity(why)
	C.free(unsafe.Pointer(why))

	return func() { C.emberEndActivity(activity) }
}
