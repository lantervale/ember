import XCTest

// Touch works examples/17-controls in a simulator as a finger does. Each step says which part of
// the screen, in points, it must change: the example's loading bar moves all the time.
final class Touch: XCTestCase {
	private let app = XCUIApplication(bundleIdentifier: "dev.ember.controls")

	override func setUp() {
		continueAfterFailure = true
		app.launch()
		XCTAssertTrue(app.wait(for: .runningForeground, timeout: 60))
		sleep(8)
	}

	func testAFingerWorksTheControls() throws {
		let volume = CGRect(x: 100, y: 136, width: 260, height: 18)
		try step("1-slide", changes: volume) {
			drag(from: CGPoint(x: 284, y: 145), to: CGPoint(x: 150, y: 145))
		}

		let fullscreen = CGRect(x: 124, y: 198, width: 14, height: 14)
		try step("2-check", changes: fullscreen) {
			place(CGPoint(x: 131, y: 205)).tap()
		}

		let slots = CGRect(x: 44, y: 262, width: 280, height: 80)
		try step("3-open", changes: slots) {
			place(CGPoint(x: 200, y: 239)).tap()
		}
		try step("4-scroll", changes: slots) {
			drag(from: CGPoint(x: 180, y: 335), to: CGPoint(x: 180, y: 285))
		}

		// The caret, which blinks after the name, stays out of what must change.
		let afterTheName = CGRect(x: 134, y: 100, width: 60, height: 22)
		try step("5-type", changes: afterTheName) {
			place(CGPoint(x: 300, y: 111)).tap()
			XCTAssertTrue(app.keyboards.firstMatch.waitForExistence(timeout: 20), "the keyboard came up")
			passTheIntroduction()
			for letter in ["m", "e", "m"] {
				app.keyboards.keys[letter].tap()
			}
		}

		XCTAssertEqual(app.state, .runningForeground)
	}

	// passTheIntroduction closes what a new simulator shows over its keyboard's keys.
	private func passTheIntroduction() {
		let go = app.buttons["Continue"]
		if go.waitForExistence(timeout: 5) {
			go.tap()
			sleep(1)
		}
	}

	private func place(_ point: CGPoint) -> XCUICoordinate {
		let corner = app.coordinate(withNormalizedOffset: .zero)

		return corner.withOffset(CGVector(dx: point.x, dy: point.y))
	}

	private func drag(from start: CGPoint, to end: CGPoint) {
		place(start).press(forDuration: 0.05, thenDragTo: place(end))
	}

	private func step(_ name: String, changes part: CGRect, _ act: () throws -> Void) throws {
		let before = try pixels(of: part)
		try act()
		sleep(3)

		let folder = URL(fileURLWithPath: ProcessInfo.processInfo.environment["EMBER_OUT"]!)
		let picture = XCUIScreen.main.screenshot().pngRepresentation
		try picture.write(to: folder.appendingPathComponent(name + ".png"))

		XCTAssertNotEqual(before, try pixels(of: part), "\(name) changed its part of the screen")
	}

	private func pixels(of part: CGRect) throws -> Data {
		let shot = XCUIScreen.main.screenshot().image
		let scale = shot.scale
		let area = CGRect(
			x: part.minX * scale,
			y: part.minY * scale,
			width: part.width * scale,
			height: part.height * scale
		)
		let cut = try XCTUnwrap(shot.cgImage?.cropping(to: area))

		return try XCTUnwrap(UIImage(cgImage: cut).pngData())
	}
}
