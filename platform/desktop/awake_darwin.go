//go:build darwin

package desktop

/*
#cgo LDFLAGS: -framework IOKit -framework CoreFoundation
#include <IOKit/pwr_mgt/IOPMLib.h>
#include <CoreFoundation/CoreFoundation.h>

static IOPMAssertionID emberAwake;

// The assertion keeps the display from sleeping while the user is idle;
// the system gives it back when the process ends, however it ends.
static int emberHoldDisplay(const char *reason) {
	CFStringRef why = CFStringCreateWithCString(NULL, reason, kCFStringEncodingUTF8);
	IOReturn r = IOPMAssertionCreateWithName(kIOPMAssertionTypePreventUserIdleDisplaySleep,
		kIOPMAssertionLevelOn, why, &emberAwake);
	CFRelease(why);
	return r == kIOReturnSuccess;
}

static void emberReleaseDisplay(void) {
	if (emberAwake) {
		IOPMAssertionRelease(emberAwake);
		emberAwake = 0;
	}
}

// The C side ends here.
*/
import "C"

import "unsafe"

// darwinDisplay is IOKit's power management.
type darwinDisplay struct{}

func (darwinDisplay) hold(reason string) {
	why := C.CString(reason)
	C.emberHoldDisplay(why)
	C.free(unsafe.Pointer(why))
}

func (darwinDisplay) release() { C.emberReleaseDisplay() }

func systemDisplay() awakeSystem { return darwinDisplay{} }
