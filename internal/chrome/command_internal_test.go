//go:build chrome && unix

package chrome

import (
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestCloseDoesNotWaitForAHelperThatOutlivesChrome(t *testing.T) {
	b := &Browser{dir: t.TempDir()}
	b.cmd = b.command("/bin/sh", "-c", "sleep 5 & echo helper started >&2; sleep 5")
	require.NoError(t, b.cmd.Start())
	helperStarted := func() bool {
		return strings.Contains(b.said.Said(), "helper started")
	}
	require.Eventually(t, helperStarted, 2*time.Second, 10*time.Millisecond)

	start := time.Now()
	b.Close()

	assert.Less(t, time.Since(start), 3*time.Second, "Close waited for the helper's 5 s")
}
