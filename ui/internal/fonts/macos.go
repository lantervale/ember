package fonts

import (
	"os"
	"regexp"
	"runtime"
	"strconv"
	"strings"
)

// systemVersionFile is where macOS writes its version, a property list
// every process may read.
const systemVersionFile = "/System/Library/CoreServices/SystemVersion.plist"

// kanaInPingFang reports whether this machine's CoreText cascades kana
// and the punctuation Chinese, Japanese and Korean share to PingFang SC
// when the text has no language, as it does from macOS 26.6: before,
// Hiragino Sans came first for them. Chrome follows the cascade, so ember
// does too; a page with a `lang` is untouched (decision 0227).
//
//nolint:gochecknoglobals // the machine's, read once
var kanaInPingFang = runtime.GOOS == goosDarwin && kanaCascadeToPingFang(macOSVersion())

// KanaCascadesToPingFang reports whether the machine's platform draws
// kana without a language in PingFang SC, a face ember cannot draw: the
// comparisons with Chrome leave such text out there.
func KanaCascadesToPingFang() bool { return kanaInPingFang }

// macOSVersion is the running macOS's ProductVersion, "" where it is not
// known.
func macOSVersion() string {
	plist, err := os.ReadFile(systemVersionFile)
	if err != nil {
		return ""
	}

	return productVersion(plist)
}

var productVersionKey = regexp.MustCompile(`<key>ProductVersion</key>\s*<string>([^<]*)</string>`)

// productVersion is the ProductVersion the system version plist holds.
func productVersion(plist []byte) string {
	m := productVersionKey.FindSubmatch(plist)
	if m == nil {
		return ""
	}

	return string(m[1])
}

// kanaCascadeToPingFang reports whether macOS version cascades kana
// without a language to PingFang SC: measured on 26.4.1 (Hiragino Sans)
// and 26.6.2 (PingFang SC), the change placed at 26.6.
func kanaCascadeToPingFang(version string) bool {
	parts := strings.Split(version, ".")
	if len(parts) < 2 {
		return false
	}
	major, err := strconv.Atoi(parts[0])
	if err != nil {
		return false
	}
	minor, err := strconv.Atoi(parts[1])
	if err != nil {
		return false
	}

	if major != 26 {
		return major > 26
	}

	return minor >= 6
}
