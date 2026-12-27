package main

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const (
	pro   = `{"udid": "PRO", "name": "iPhone 18 Pro", "state": "Shutdown", "isAvailable": true}`
	old   = `{"udid": "OLD", "name": "iPhone 15", "state": "Shutdown", "isAvailable": true}`
	pad   = `{"udid": "PAD", "name": "iPad Pro", "state": "Shutdown", "isAvailable": true}`
	padOn = `{"udid": "PAD", "name": "iPad Pro", "state": "Booted", "isAvailable": true}`
	oldOn = `{"udid": "OLD", "name": "iPhone 15", "state": "Booted", "isAvailable": true}`
	lost  = `{"udid": "LOST", "name": "iPhone 14", "state": "Shutdown", "isAvailable": false}`
	watch = `{"udid": "WATCH", "name": "Apple Watch", "state": "Booted", "isAvailable": true}`
)

func listOf(runtimes string) []byte { return []byte(`{"devices": {` + runtimes + `}}`) }

func on(runtime, devices string) string {
	return `"com.apple.CoreSimulator.SimRuntime.` + runtime + `": [` + devices + `]`
}

func TestTheSimulatorIsTheOneThatRunsElseAnIPhoneOfTheNewestIOS(t *testing.T) {
	tests := map[string]struct {
		runtimes string
		want     simulator
	}{
		"one runs": {
			runtimes: on("iOS-27-3", pro) + "," + on("iOS-17-5", oldOn),
			want:     simulator{ID: "OLD", Name: "iPhone 15", State: "Booted", Available: true},
		},
		"an iPad runs": {
			runtimes: on("iOS-27-3", pro+","+padOn),
			want:     simulator{ID: "PAD", Name: "iPad Pro", State: "Booted", Available: true},
		},
		"none runs": {
			runtimes: on("iOS-9-3", old) + "," + on("iOS-27-3", pad+","+pro) + "," + on("iOS-26-5", old),
			want:     simulator{ID: "PRO", Name: "iPhone 18 Pro", State: "Shutdown", Available: true},
		},
		"the newest has no iPhone": {
			runtimes: on("iOS-27-3", pad) + "," + on("iOS-26-5", lost+","+old),
			want:     simulator{ID: "OLD", Name: "iPhone 15", State: "Shutdown", Available: true},
		},
		"a watch runs": {
			runtimes: on("watchOS-12-0", watch) + "," + on("iOS-27-3", pro),
			want:     simulator{ID: "PRO", Name: "iPhone 18 Pro", State: "Shutdown", Available: true},
		},
	}

	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			got, err := chosen(listOf(tt.runtimes))

			require.NoError(t, err)
			assert.Equal(t, tt.want, got)
		})
	}
}

func TestAMacWithNoSimulatorIsToldWhatToInstall(t *testing.T) {
	_, err := chosen(listOf(on("watchOS-12-0", watch)))
	assert.ErrorContains(t, err, "xcodebuild -downloadPlatform iOS")

	_, err = chosen(listOf(on("iOS-27-3", lost)))
	assert.ErrorContains(t, err, "xcodebuild -downloadPlatform iOS")

	_, err = chosen(listOf(on("iOS-27-3", pad)))
	assert.ErrorContains(t, err, "xcrun simctl create")
}
