#!/bin/sh
# Checks out into DIR the part of web-platform-tests the reftests need, at
# the commit the gate's list names, and writes its manifest. Ready for
# EMBER_WPT=DIR task reftest.
#
#	ui/internal/reftest/scripts/wpt.sh DIR [LIST]
#
# EMBER_WPT_REPOSITORY replaces the repository, for the script's test.
set -eu

here=$(cd "$(dirname "$0")/.." && pwd)
dir=$1
list=${2:-$here/testdata/expected.txt}
repository=${EMBER_WPT_REPOSITORY:-https://github.com/web-platform-tests/wpt}

commit=$(sed -n '1s/.* at WPT \([0-9a-f]\{40\}\) .*/\1/p' "$list")
if [ -z "$commit" ]; then
	echo "wpt: the first line of $list names no WPT commit" >&2
	exit 1
fi

if [ ! -d "$dir/.git" ]; then
	git init -q "$dir"
	git -C "$dir" remote add origin "$repository"
fi

git -C "$dir" sparse-checkout set --cone tools resources common docs fonts images interfaces css
git -C "$dir" fetch -q --depth 1 --filter=blob:none origin "$commit"
git -C "$dir" checkout -q --detach "$commit"

python3 "$dir/wpt" manifest --no-download
test -s "$dir/MANIFEST.json"
