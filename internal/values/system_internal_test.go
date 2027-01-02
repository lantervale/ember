package values

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestWindowsHasSystemColoursOfItsOwn(t *testing.T) {
	t.Parallel()
	mac, linux, windows := systemColoursOn("darwin"), systemColoursOn("linux"), systemColoursOn("windows")

	assert.Equal(t, mac, linux)
	assert.Len(t, windows, len(mac))
	assert.Equal(t, channels(0xefefefff), mac["buttonface"].Light)
	assert.Equal(t, channels(0xf0f0f0ff), windows["buttonface"].Light)
	assert.Equal(t, mac["buttonface"].Dark, windows["buttonface"].Dark)
	assert.Equal(t, mac["canvas"], windows["canvas"])
	for name := range windowsColours {
		assert.Contains(t, mac, name)
		assert.NotEqual(t, mac[name], windows[name], name)
		assert.Equal(t, name, windows[name].Name)
	}
}
