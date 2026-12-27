#import <QuartzCore/CAMetalLayer.h>
#import <UIKit/UIKit.h>

#include <stdlib.h>
#include <string.h>

#include "_cgo_export.h"
#include "view_ios.h"

// The view, the window and the display link live as long as the app does.

// EmberTyping is what the screen's keyboard types into. It is no view of the program's: the
// keyboard shows while it has the keys, and what it is given goes to the window's input.
@interface EmberTyping : UIView <UIKeyInput>
@end

@implementation EmberTyping

- (BOOL)canBecomeFirstResponder {
	return YES;
}

// hasText is yes always: the keyboard's erase key does nothing without.
- (BOOL)hasText {
	return YES;
}

- (void)insertText:(NSString *)text {
	emberInsert((char *)text.UTF8String);
}

- (void)deleteBackward {
	emberErase();
}

// The program's text is not the system's to correct: it sees none of what is written.
- (UITextAutocorrectionType)autocorrectionType {
	return UITextAutocorrectionTypeNo;
}

- (UITextAutocapitalizationType)autocapitalizationType {
	return UITextAutocapitalizationTypeNone;
}

- (UITextSpellCheckingType)spellCheckingType {
	return UITextSpellCheckingTypeNo;
}

@end

static EmberTyping *emberTyping;

@interface EmberView : UIView
@end

@implementation EmberView

- (BOOL)canBecomeFirstResponder {
	return YES;
}

// A key of a plugged-in keyboard comes here, from EmberTyping too, which is inside.
- (void)pressesBegan:(NSSet<UIPress *> *)presses withEvent:(UIPressesEvent *)event {
	for (UIPress *press in presses) {
		if (press.key != nil) {
			emberKey((int)press.key.keyCode, 1);
		}
	}
	[super pressesBegan:presses withEvent:event];
}

- (void)pressesEnded:(NSSet<UIPress *> *)presses withEvent:(UIPressesEvent *)event {
	for (UIPress *press in presses) {
		if (press.key != nil) {
			emberKey((int)press.key.keyCode, 0);
		}
	}
	[super pressesEnded:presses withEvent:event];
}

- (void)pressesCancelled:(NSSet<UIPress *> *)presses withEvent:(UIPressesEvent *)event {
	for (UIPress *press in presses) {
		if (press.key != nil) {
			emberKey((int)press.key.keyCode, 0);
		}
	}
	[super pressesCancelled:presses withEvent:event];
}

+ (Class)layerClass {
	return [CAMetalLayer class];
}

- (void)layoutSubviews {
	[super layoutSubviews];

	CGFloat scale = self.traitCollection.displayScale;
	self.layer.contentsScale = scale;

	CGSize size = self.bounds.size;
	emberLaidOut((void *)self.layer, size.width, size.height, scale);
}

// tellSettings gives the user's settings to the program: 1 light and 2 dark, 1 full
// motion and 2 less, 1 plain contrast and 2 more, as platform numbers them, and the languages.
- (void)tellSettings {
	int appearance = 0;
	switch (self.traitCollection.userInterfaceStyle) {
	case UIUserInterfaceStyleLight:
		appearance = 1;
		break;
	case UIUserInterfaceStyleDark:
		appearance = 2;
		break;
	default:
		break;
	}
	int motion = UIAccessibilityIsReduceMotionEnabled() ? 2 : 1;
	int contrast = UIAccessibilityDarkerSystemColorsEnabled() ? 2 : 1;
	NSString *languages = [[NSLocale preferredLanguages] componentsJoinedByString:@" "];

	emberSettings(appearance, motion, contrast, (char *)languages.UTF8String);
}

- (void)settingsChanged:(NSNotification *)note {
	[self tellSettings];
}

- (void)watchSettings {
	NSNotificationCenter *center = [NSNotificationCenter defaultCenter];
	for (NSNotificationName name in @[
			 UIAccessibilityReduceMotionStatusDidChangeNotification,
			 UIAccessibilityDarkerSystemColorsStatusDidChangeNotification,
			 NSCurrentLocaleDidChangeNotification,
		 ]) {
		[center addObserver:self selector:@selector(settingsChanged:) name:name object:nil];
	}
}

// iOS 17 has another way to hear of it, which iOS 16 lacks; this one works on both.
#pragma clang diagnostic push
#pragma clang diagnostic ignored "-Wdeprecated-declarations"
- (void)traitCollectionDidChange:(UITraitCollection *)before {
	[super traitCollectionDidChange:before];
	[self tellSettings];
}
#pragma clang diagnostic pop

- (void)safeAreaInsetsDidChange {
	[super safeAreaInsetsDidChange];

	UIEdgeInsets covered = self.safeAreaInsets;
	emberCovered(covered.left, covered.top, covered.right, covered.bottom);
}

// The keyboard covers the view from its top to the view's bottom. One that floats, or is
// split, as an iPad's can be, covers no edge and counts for none.
- (void)keyboardMoves:(NSNotification *)note {
	CGRect onScreen = [note.userInfo[UIKeyboardFrameEndUserInfoKey] CGRectValue];
	id<UICoordinateSpace> screen = self.window.screen.coordinateSpace;
	if (screen == nil) {
		return;
	}

	CGRect keyboard = [self convertRect:onScreen fromCoordinateSpace:screen];
	CGFloat bottom = CGRectGetMaxY(self.bounds);
	BOOL covers = CGRectGetMaxY(keyboard) > bottom - 1 && CGRectGetMinY(keyboard) < bottom;

	emberKeyboardCovers(covers ? bottom - CGRectGetMinY(keyboard) : 0);
}

- (void)touchesBegan:(NSSet<UITouch *> *)touches withEvent:(UIEvent *)event {
	for (UITouch *touch in touches) {
		CGPoint at = [touch locationInView:self];
		emberTouchDown((uintptr_t)touch, at.x, at.y);
	}
}

- (void)touchesMoved:(NSSet<UITouch *> *)touches withEvent:(UIEvent *)event {
	for (UITouch *touch in touches) {
		CGPoint at = [touch locationInView:self];
		emberTouchMove((uintptr_t)touch, at.x, at.y);
	}
}

- (void)touchesEnded:(NSSet<UITouch *> *)touches withEvent:(UIEvent *)event {
	for (UITouch *touch in touches) {
		CGPoint at = [touch locationInView:self];
		emberTouchUp((uintptr_t)touch, at.x, at.y);
	}
}

- (void)touchesCancelled:(NSSet<UITouch *> *)touches withEvent:(UIEvent *)event {
	for (UITouch *touch in touches) {
		emberTouchCancel((uintptr_t)touch);
	}
}

@end

@interface EmberController : UIViewController
@end

@implementation EmberController

- (void)loadView {
	EmberView *view = [[EmberView alloc] initWithFrame:CGRectZero];
	view.multipleTouchEnabled = YES;
	view.opaque = YES;
	emberTyping = [[EmberTyping alloc] initWithFrame:CGRectZero];
	[view addSubview:emberTyping];
	[[NSNotificationCenter defaultCenter] addObserver:view
											 selector:@selector(keyboardMoves:)
												 name:UIKeyboardWillChangeFrameNotification
											   object:nil];
	[view watchSettings];
	self.view = view;
	[view release];
}

@end

// The refreshes come while the app shows and does not rest. An app in the background must
// not draw: iOS ends one that does.
static CADisplayLink *emberLink;
static BOOL emberResting;
static BOOL emberAway;
static uint64_t emberRest;

static void emberSetLink(void) {
	emberLink.paused = emberResting || emberAway;
}

void ember_rest(double seconds) {
	emberResting = YES;
	emberSetLink();

	uint64_t rest = ++emberRest;
	if (seconds < 0) {
		return;
	}
	dispatch_time_t end = dispatch_time(DISPATCH_TIME_NOW, (int64_t)(seconds * NSEC_PER_SEC));
	dispatch_after(end, dispatch_get_main_queue(), ^{
		if (rest == emberRest) {
			emberWoken();
		}
	});
}

void ember_awake(void) {
	emberRest++;
	emberResting = NO;
	emberSetLink();
}

void ember_wake(void) {
	dispatch_async(dispatch_get_main_queue(), ^{
		emberWoken();
	});
}

@interface EmberScene : UIResponder <UIWindowSceneDelegate>
@property(nonatomic, strong) UIWindow *window;
@end

@implementation EmberScene

- (void)scene:(UIScene *)scene
	willConnectToSession:(UISceneSession *)session
				 options:(UISceneConnectionOptions *)options {
	EmberController *controller = [[EmberController alloc] init];
	self.window = [[[UIWindow alloc] initWithWindowScene:(UIWindowScene *)scene] autorelease];
	self.window.rootViewController = controller;
	[controller release];
	[self.window makeKeyAndVisible];
	[emberTyping.superview becomeFirstResponder];
	[(EmberView *)controller.view tellSettings];

	emberLink = [CADisplayLink displayLinkWithTarget:self selector:@selector(refreshed:)];
	[emberLink addToRunLoop:[NSRunLoop mainRunLoop] forMode:NSRunLoopCommonModes];
}

- (void)refreshed:(CADisplayLink *)link {
	emberFrame();
}

- (void)sceneDidBecomeActive:(UIScene *)scene {
	emberFocused(1);
}

- (void)sceneWillResignActive:(UIScene *)scene {
	emberFocused(0);
}

- (void)sceneDidEnterBackground:(UIScene *)scene {
	emberAway = YES;
	emberSetLink();
}

- (void)sceneWillEnterForeground:(UIScene *)scene {
	emberAway = NO;
	emberSetLink();
	emberBack();
}

@end

@interface EmberApp : UIResponder <UIApplicationDelegate>
@end

@implementation EmberApp

- (UISceneConfiguration *)application:(UIApplication *)application
	configurationForConnectingSceneSession:(UISceneSession *)session
								   options:(UISceneConnectionOptions *)options {
	UISceneConfiguration *scene = [UISceneConfiguration configurationWithName:nil sessionRole:session.role];
	scene.delegateClass = [EmberScene class];
	return scene;
}

@end

void ember_run(void) {
	@autoreleasepool {
		static char name[] = "ember";
		char *argv[] = {name, NULL};
		UIApplicationMain(1, argv, nil, NSStringFromClass([EmberApp class]));
	}
}

char *ember_clipboard(void) {
	@autoreleasepool {
		NSString *text = [UIPasteboard generalPasteboard].string;
		return text ? strdup(text.UTF8String) : NULL;
	}
}

void ember_set_clipboard(const char *text) {
	@autoreleasepool {
		[UIPasteboard generalPasteboard].string = [NSString stringWithUTF8String:text];
	}
}

void ember_keyboard(int shown) {
	@autoreleasepool {
		UIResponder *keys = shown ? emberTyping : emberTyping.superview;
		[keys becomeFirstResponder];
	}
}
