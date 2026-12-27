#!/bin/sh
# Fetches the wgpu-native library matching the vendored header into
# internal/wgpu/lib/<os>-<arch>/, which git ignores. A game run from the
# source tree loads it from there. The iOS simulator's library is its own
# build, for GOOS=ios all the same: "iossimulator" as the os fetches it,
# into iossimulator-<arch>/.
#
#	internal/wgpu/scripts/fetch.sh [goos goarch]
#
# EMBER_WGPU_RELEASES replaces the download host (a file:// folder laid
# out as it, for the script's test), EMBER_WGPU_FETCH_INTO the lib folder.
set -eu
here=$(cd "$(dirname "$0")/.." && pwd)
version=$(tr -d '[:space:]' < "$here/include/VERSION")
goos=${1:-$(go env GOOS)}
goarch=${2:-$(go env GOARCH)}
case "$goos-$goarch" in
	darwin-arm64) asset=macos-aarch64; lib=libwgpu_native.dylib ;;
	darwin-amd64) asset=macos-x86_64; lib=libwgpu_native.dylib ;;
	linux-amd64) asset=linux-x86_64; lib=libwgpu_native.so ;;
	linux-arm64) asset=linux-aarch64; lib=libwgpu_native.so ;;
	windows-amd64) asset=windows-x86_64-gnu; lib=wgpu_native.dll ;;
	windows-arm64) asset=windows-aarch64-msvc; lib=wgpu_native.dll ;;
	ios-arm64) asset=ios-aarch64; lib=libwgpu_native.dylib ;;
	iossimulator-arm64) asset=ios-aarch64-simulator; lib=libwgpu_native.dylib ;;
	iossimulator-amd64) asset=ios-x86_64-simulator; lib=libwgpu_native.dylib ;;
	*) echo "fetch: no wgpu-native build for $goos-$goarch" >&2; exit 1 ;;
esac
releases=${EMBER_WGPU_RELEASES:-https://github.com/gfx-rs/wgpu-native/releases/download}
out="${EMBER_WGPU_FETCH_INTO:-$here/lib}/$goos-$goarch"

# windowsTar prints the path of Windows' own tar (bsdtar, which reads
# zips) when this is Windows, under whichever name the shell has the
# system root, as a Unix path when cygpath is there to say it.
windowsTar() {
	for root in "${SYSTEMROOT:-}" "${SystemRoot:-}" "${WINDIR:-}" 'C:\Windows'; do
		[ -n "$root" ] || continue
		candidate=$(printf %s "$root" | tr '\\' /)/System32/tar.exe
		if command -v cygpath > /dev/null 2>&1; then
			candidate=$(cygpath -u "$candidate")
		fi
		if [ -f "$candidate" ]; then
			printf %s "$candidate"
			return 0
		fi
	done
	return 1
}

# unzipped extracts the zip into the folder: with unzip, which Windows
# lacks; else with Windows' own tar, called by its path, since the tar
# first on PATH there may be GNU's, which reads no zip (Git's sh puts its
# /usr/bin ahead of any PATH on a GitHub runner, issue #566); else with
# the tar on PATH.
unzipped() {
	zip=$1
	into=$2
	if command -v unzip > /dev/null 2>&1; then
		unzip -q -o "$zip" -d "$into"
		return
	fi
	if tarexe=$(windowsTar); then
		if command -v cygpath > /dev/null 2>&1; then
			zip=$(cygpath -w "$zip")
			into=$(cygpath -w "$into")
		fi
		"$tarexe" -xf "$zip" -C "$into"
		return
	fi
	tar -xf "$zip" -C "$into"
}

mkdir -p "$out"
tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT
url="$releases/$version/wgpu-$asset-release.zip"
echo "fetch: $url"
curl -fsSL -o "$tmp/wgpu.zip" "$url"
mkdir -p "$tmp/x"
unzipped "$tmp/wgpu.zip" "$tmp/x"
found=$(find "$tmp/x" -name "$lib" | head -1)
if [ -z "$found" ]; then
	echo "fetch: $lib not in the release" >&2
	exit 1
fi
cp "$found" "$out/$lib"
echo "fetch: $out/$lib"
