#!/bin/bash
# What Chrome leaves for a scroll bar, and what the test says, in each state of the Mac's setting.
style() {
  osascript -l JavaScript -e 'ObjC.import("AppKit"); ["classic", "overlay"][$.NSScroller.preferredScrollerStyle] +
    ", legacy " + $.NSScroller.scrollerWidthForControlSizeScrollerStyle(0, 0) +
    ", overlay " + $.NSScroller.scrollerWidthForControlSizeScrollerStyle(0, 1)'
}

ask() {
  "$EMBER_CHROME" --headless=new --no-first-run --no-default-browser-check --use-mock-keychain --disable-gpu \
    --user-data-dir="$(mktemp -d)" --virtual-time-budget=2000 --dump-dom \
    "file://$PWD/.github/measure/page.html" 2>/dev/null | grep -o 'RESULT bar[^<]*' | head -1
}

state() {
  echo "=== $1: AppleShowScrollBars $(defaults read -g AppleShowScrollBars 2>/dev/null || echo unset), system says $(style)"
  for _ in 1 2 3; do ask; done
  go test -tags chrome ./ui -count=1 -timeout 300s \
    -run 'TestABlockControlIsAsWideAsItsContentAsInChrome/(in_a_block|a_grid)$' 2>&1 |
    grep -E 'textarea|^ok|^FAIL|^--- FAIL' | cut -c1-200
}

echo "pointers:"; ioreg -r -c IOHIDPointing -l 2>/dev/null | grep -i '"product"' | sort | uniq -c
hidutil list 2>/dev/null | head -20
state "unset, first"
defaults write -g AppleShowScrollBars -string WhenScrolling
state "WhenScrolling"
defaults delete -g AppleShowScrollBars
state "unset, again"
defaults write -g AppleShowScrollBars -string Always
state "Always"
defaults delete -g AppleShowScrollBars
state "unset, at last"
