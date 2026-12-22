//go:build chrome

package chrome_test

import (
	"testing"

	"github.com/lantervale/ember/internal/chrome"
	"github.com/stretchr/testify/assert"
)

func TestAnUnattendedChromeAsksNobodyAnything(t *testing.T) {
	flags := chrome.Unattended()

	assert.Contains(t, flags, "--headless=new")
	assert.Contains(t, flags, "--use-mock-keychain", "macOS would ask for the keychain's password, and Chrome wait for it")
	assert.Contains(t, flags, "--no-first-run")
	assert.Contains(t, flags, "--no-default-browser-check")
}
