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
	self.view = view;
	[view release];
}

@end

@interface EmberScene : UIResponder <UIWindowSceneDelegate>
@property(nonatomic, strong) UIWindow *window;
@property(nonatomic, strong) CADisplayLink *link;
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

	self.link = [CADisplayLink displayLinkWithTarget:self selector:@selector(refreshed:)];
	[self.link addToRunLoop:[NSRunLoop mainRunLoop] forMode:NSRunLoopCommonModes];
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
	self.link.paused = YES;
}

- (void)sceneWillEnterForeground:(UIScene *)scene {
	emberBack();
	self.link.paused = NO;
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
