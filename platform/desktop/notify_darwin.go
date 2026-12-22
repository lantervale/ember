//go:build darwin

package desktop

/*
#cgo CFLAGS: -x objective-c
#cgo LDFLAGS: -framework Foundation -framework UserNotifications
#import <Foundation/Foundation.h>
#import <UserNotifications/UserNotifications.h>
#include <stdlib.h>
#include <string.h>

// As platform.NotifyPermission.
enum { emberNotifyUnknown, emberNotifyAllowed, emberNotifyDenied, emberNotifyUnavailable };

static int emberNotifyAnswer;
static NSMutableArray<NSString *> *emberNotifyClicks;

extern void emberWakeLoop(void);

// emberNotifyClicked notes a click on the notification of id and wakes
// the loop to take it: the system calls it on a thread of its own.
static void emberNotifyClicked(NSString *id) {
	if (!emberNotifyClicks) {
		emberNotifyClicks = [[NSMutableArray alloc] init];
	}
	@synchronized(emberNotifyClicks) {
		[emberNotifyClicks addObject:id ? id : @""];
	}
	emberWakeLoop();
}

// EmberNotifyDelegate shows the program's notifications while it is in
// front too, and notes the clicks on them, which the system calls on a
// thread of its own.
@interface EmberNotifyDelegate : NSObject <UNUserNotificationCenterDelegate>
@end

@implementation EmberNotifyDelegate
- (void)userNotificationCenter:(UNUserNotificationCenter *)center
	willPresentNotification:(UNNotification *)notification
	withCompletionHandler:(void (^)(UNNotificationPresentationOptions))done {
	done(UNNotificationPresentationOptionBanner | UNNotificationPresentationOptionList);
}

- (void)userNotificationCenter:(UNUserNotificationCenter *)center
	didReceiveNotificationResponse:(UNNotificationResponse *)response
	withCompletionHandler:(void (^)(void))done {
	if ([response.actionIdentifier isEqualToString:UNNotificationDefaultActionIdentifier]) {
		NSString *id = response.notification.request.content.userInfo[@"ember-id"];
		emberNotifyClicked(id);
	}
	done();
}
@end

static void emberNotifySet(int answer) { __atomic_store_n(&emberNotifyAnswer, answer, __ATOMIC_SEQ_CST); }

static int emberNotifyGet(void) { return __atomic_load_n(&emberNotifyAnswer, __ATOMIC_SEQ_CST); }

static int emberNotifyAnswerOf(UNAuthorizationStatus status) {
	switch (status) {
	case UNAuthorizationStatusAuthorized:
	case UNAuthorizationStatusProvisional:
		return emberNotifyAllowed;
	case UNAuthorizationStatusDenied:
		return emberNotifyDenied;
	default:
		return emberNotifyUnknown;
	}
}

// The system gives notifications only to an app bundle with an
// identifier: outside one, UNUserNotificationCenter throws, so the
// program is told it cannot notify and never touches it.
static void emberNotifyStart(void) {
	@autoreleasepool {
		if (![[NSBundle mainBundle] bundleIdentifier]) {
			emberNotifySet(emberNotifyUnavailable);
			return;
		}
		emberNotifyClicks = [[NSMutableArray alloc] init];
		UNUserNotificationCenter *center = [UNUserNotificationCenter currentNotificationCenter];
		center.delegate = [[EmberNotifyDelegate alloc] init];
		[center getNotificationSettingsWithCompletionHandler:^(UNNotificationSettings *settings) {
			emberNotifySet(emberNotifyAnswerOf(settings.authorizationStatus));
		}];
	}
}

// The system asks the user once, and later answers what they chose; the
// answer comes on a thread of its own. then runs once it is known.
static void emberNotifyAsk(void (^then)(BOOL)) {
	if (emberNotifyGet() == emberNotifyUnavailable) {
		return;
	}
	UNAuthorizationOptions options = UNAuthorizationOptionAlert | UNAuthorizationOptionSound;
	[[UNUserNotificationCenter currentNotificationCenter] requestAuthorizationWithOptions:options
		completionHandler:^(BOOL granted, NSError *error) {
			emberNotifySet(granted ? emberNotifyAllowed : emberNotifyDenied);
			if (then) {
				then(granted);
			}
		}];
}

static void emberNotifyRequest(void) {
	@autoreleasepool {
		emberNotifyAsk(nil);
	}
}

static void emberNotifyPost(const char *ident, const char *title, const char *text) {
	@autoreleasepool {
		if (emberNotifyGet() == emberNotifyUnavailable) {
			return;
		}
		UNMutableNotificationContent *content = [[[UNMutableNotificationContent alloc] init] autorelease];
		NSString *id = [NSString stringWithUTF8String:ident];
		content.title = [NSString stringWithUTF8String:title];
		content.body = [NSString stringWithUTF8String:text];
		content.userInfo = @{@"ember-id": id};
		NSString *key = id.length ? id : [[NSUUID UUID] UUIDString];
		UNNotificationRequest *request = [UNNotificationRequest requestWithIdentifier:key content:content trigger:nil];
		[request retain];
		emberNotifyAsk(^(BOOL granted) {
			if (granted) {
				[[UNUserNotificationCenter currentNotificationCenter] addNotificationRequest:request
					withCompletionHandler:nil];
			}
			[request release];
		});
	}
}

// The system calls the delegate on the main queue, which GLFW's polling
// never drains: without a turn of the run loop here the program shows no
// banner in front and never hears a click.
static void emberNotifyDrain(void) {
	@autoreleasepool {
		CFRunLoopRunInMode(kCFRunLoopDefaultMode, 0, true);
	}
}

// emberNotifyTakeClick is the ID of the oldest click not taken yet, to be
// freed, or NULL when there is none.
static char *emberNotifyTakeClick(void) {
	@autoreleasepool {
		if (!emberNotifyClicks) {
			return NULL;
		}
		@synchronized(emberNotifyClicks) {
			if (emberNotifyClicks.count == 0) {
				return NULL;
			}
			NSString *id = emberNotifyClicks[0];
			char *taken = strdup(id.UTF8String);
			[emberNotifyClicks removeObjectAtIndex:0];
			return taken;
		}
	}
}

// The C side ends here.
// emberFeignClick clicks the notification of id as the system does, for
// a test.
static void emberFeignClick(const char *id) {
	@autoreleasepool {
		emberNotifyClicked([NSString stringWithUTF8String:id]);
	}
}
*/
import "C"

import (
	"unsafe"

	"github.com/lantervale/ember/platform"
)

// darwinNotifications is macOS's UserNotifications, for a program in an
// app bundle.
type darwinNotifications struct{}

func (darwinNotifications) start() { C.emberNotifyStart() }

func (darwinNotifications) ask() { C.emberNotifyRequest() }

func (darwinNotifications) post(note platform.Notification) {
	id := C.CString(note.ID)
	title := C.CString(note.Title)
	text := C.CString(note.Text)

	C.emberNotifyPost(id, title, text)

	C.free(unsafe.Pointer(id))
	C.free(unsafe.Pointer(title))
	C.free(unsafe.Pointer(text))
}

func (darwinNotifications) answer() platform.NotifyPermission {
	return platform.NotifyPermission(C.emberNotifyGet())
}

// feignClick clicks the notification of id as the system does, on a
// thread of its own.
func feignClick(id string) {
	text := C.CString(id)
	C.emberFeignClick(text)
	C.free(unsafe.Pointer(text))
}

func (darwinNotifications) takeClicks() []string {
	C.emberNotifyDrain()

	var clicks []string

	for {
		taken := C.emberNotifyTakeClick()
		if taken == nil {
			return clicks
		}

		clicks = append(clicks, C.GoString(taken))
		C.free(unsafe.Pointer(taken))
	}
}

func systemNotifications() notifySystem { return darwinNotifications{} }
