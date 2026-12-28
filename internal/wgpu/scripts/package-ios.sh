#!/bin/sh
# Builds a game as an iOS app into $DIST (dist by default):
# <name>-ios-<simulator|phone>/<name>.app, the wgpu-native library it loads in
# Frameworks and its licences beside. Needs a Mac with Xcode.
#
#	internal/wgpu/scripts/package-ios.sh <package> <name> [simulator|phone]
#
# The app needs iOS $IOS_MIN (16.0 by default) and is named dev.ember.<name>, or
# $BUNDLE_ID. It is signed ad hoc, which the simulator takes:
#
#	xcrun simctl install booted <name>.app
#	xcrun simctl launch --console booted dev.ember.<name>
#
# A phone takes only an app signed for it, with a certificate and a provisioning
# profile of an Apple account: $SIGN_AS names the certificate, $PROFILE the
# profile's file.
set -eu
if [ $# -lt 2 ]; then
	echo "usage: package-ios.sh <package> <name> [simulator|phone]" >&2
	exit 2
fi
pkg=$1
name=$2
device=${3:-simulator}
here=$(cd "$(dirname "$0")/.." && pwd)
min=${IOS_MIN:-16.0}
bundle=${BUNDLE_ID:-dev.ember.$name}
signature=${SIGN_AS:--}

case "$device" in
	simulator) system=iossimulator; sdk=iphonesimulator; platform=iPhoneSimulator; target=arm64-apple-ios$min-simulator ;;
	phone) system=ios; sdk=iphoneos; platform=iPhoneOS; target=arm64-apple-ios$min ;;
	*) echo "package-ios: no device $device" >&2; exit 2 ;;
esac

lib=libwgpu_native.dylib
src="$here/lib/$system-arm64/$lib"
[ -f "$src" ] || "$here/scripts/fetch.sh" "$system" arm64

app="${DIST:-dist}/$name-ios-$device/$name.app"
rm -rf "$app"
mkdir -p "$app/Frameworks"

CGO_ENABLED=1 GOOS=ios GOARCH=arm64 CC="xcrun --sdk $sdk clang -target $target" \
	go build -trimpath -ldflags "-s -w" -o "$app/$name" "$pkg"

cp "$src" "$app/Frameworks/$lib"
install_name_tool -id "@rpath/$lib" "$app/Frameworks/$lib"
cp "$here"/include/webgpu/LICENSE-wgpu-native.* "$app/"

cat > "$app/Info.plist" <<EOF
<?xml version="1.0" encoding="UTF-8"?>
<!DOCTYPE plist PUBLIC "-//Apple//DTD PLIST 1.0//EN" "http://www.apple.com/DTDs/PropertyList-1.0.dtd">
<plist version="1.0">
<dict>
	<key>CFBundleExecutable</key><string>$name</string>
	<key>CFBundleIdentifier</key><string>$bundle</string>
	<key>CFBundleName</key><string>$name</string>
	<key>CFBundlePackageType</key><string>APPL</string>
	<key>CFBundleShortVersionString</key><string>${VERSION:-0.0.0}</string>
	<key>CFBundleVersion</key><string>${VERSION:-0.0.0}</string>
	<key>CFBundleSupportedPlatforms</key><array><string>$platform</string></array>
	<key>LSRequiresIPhoneOS</key><true/>
	<key>MinimumOSVersion</key><string>$min</string>
	<key>UIDeviceFamily</key><array><integer>1</integer><integer>2</integer></array>
	<key>UILaunchScreen</key><dict/>
	<key>UIApplicationSceneManifest</key>
	<dict>
		<key>UIApplicationSupportsMultipleScenes</key><false/>
	</dict>
	<key>UISupportedInterfaceOrientations</key>
	<array>
		<string>UIInterfaceOrientationPortrait</string>
		<string>UIInterfaceOrientationLandscapeLeft</string>
		<string>UIInterfaceOrientationLandscapeRight</string>
	</array>
</dict>
</plist>
EOF
plutil -lint -s "$app/Info.plist"

[ -z "${PROFILE:-}" ] || cp "$PROFILE" "$app/embedded.mobileprovision"
codesign --force --sign "$signature" "$app/Frameworks/$lib"
codesign --force --sign "$signature" "$app"
codesign --verify --strict "$app"
echo "package-ios: $app"
