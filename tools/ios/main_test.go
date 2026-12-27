package main

import (
	"context"
	"errors"
	"io"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// fakeMac notes the commands it is given, and fails those that begin as fails does.
type fakeMac struct {
	devices string
	fails   string
	ran     []string
	// during is called when a command that begins as at runs.
	at     string
	during func()
}

var errFake = errors.New("exit status 1")

func (m *fakeMac) command(args []string) error {
	line := strings.Join(args, " ")
	m.ran = append(m.ran, line)
	if m.at != "" && strings.HasPrefix(line, m.at) {
		m.during()
	}
	if m.fails != "" && strings.HasPrefix(line, m.fails) {
		return errFake
	}

	return nil
}

func (m *fakeMac) run(_ context.Context, _ io.Writer, args ...string) error { return m.command(args) }

func (m *fakeMac) output(_ context.Context, args ...string) ([]byte, error) {
	return listOf(m.devices), m.command(args)
}

const (
	sdk      = "xcrun --sdk iphonesimulator --show-sdk-path"
	list     = "xcrun simctl list -j devices"
	build    = "sh internal/wgpu/scripts/package-ios.sh ./examples/17-controls controls simulator"
	boot     = "xcrun simctl boot PRO"
	booted   = "xcrun simctl bootstatus PRO"
	install  = "xcrun simctl install PRO dist/controls-ios-simulator/controls.app"
	launch   = "xcrun simctl launch --console-pty --terminate-running-process PRO dev.ember.controls"
	shutdown = "xcrun simctl shutdown PRO"
)

func TestOneCommandBuildsStartsASimulatorAndRunsTheProgram(t *testing.T) {
	mac := &fakeMac{devices: on("iOS-27-3", pro)}
	var said strings.Builder

	err := run(t.Context(), &said, "darwin", mac, []string{"./examples/17-controls"})

	require.NoError(t, err)
	assert.Equal(t, []string{sdk, list, build, boot, booted, install, launch, shutdown}, mac.ran)
	assert.Contains(t, said.String(), "iPhone 18 Pro")
}

func TestASimulatorThatRunsIsLeftRunning(t *testing.T) {
	mac := &fakeMac{devices: on("iOS-27-3", strings.Replace(pro, "Shutdown", "Booted", 1))}

	err := run(t.Context(), io.Discard, "darwin", mac, []string{"./examples/17-controls"})

	require.NoError(t, err)
	assert.Equal(t, []string{sdk, list, build, install, launch}, mac.ran)
}

func TestAWindowOpensOnlyWhenAskedAndKeepsItsSimulator(t *testing.T) {
	mac := &fakeMac{devices: on("iOS-27-3", pro)}

	err := run(t.Context(), io.Discard, "darwin", mac, []string{"-window", "./examples/17-controls"})

	require.NoError(t, err)
	hub := "open -b com.apple.dt.Devices"
	assert.Equal(t, []string{sdk, list, build, boot, booted, hub, install, launch}, mac.ran)
}

func TestAnXcodeBeforeDeviceHubShowsItsSimulatorApp(t *testing.T) {
	mac := &fakeMac{devices: on("iOS-27-3", pro), fails: "open -b com.apple.dt.Devices"}

	err := run(t.Context(), io.Discard, "darwin", mac, []string{"-window", "./examples/17-controls"})

	require.NoError(t, err)
	assert.Contains(t, mac.ran, "open -b com.apple.iphonesimulator")
}

func TestStoppingTheProgramIsNoErrorAndStillShutsTheSimulatorDown(t *testing.T) {
	ctx, stop := context.WithCancel(t.Context())
	mac := &fakeMac{devices: on("iOS-27-3", pro), fails: launch, at: launch, during: stop}

	err := run(ctx, io.Discard, "darwin", mac, []string{"./examples/17-controls"})

	require.NoError(t, err)
	assert.Equal(t, shutdown, mac.ran[len(mac.ran)-1])
}

func TestWhatIsMissingIsSaidBeforeAnythingIsBuilt(t *testing.T) {
	tests := map[string]struct {
		goos string
		mac  *fakeMac
		args []string
		want string
	}{
		"another system":  {"linux", &fakeMac{}, []string{"."}, "needs a Mac"},
		"no Xcode":        {"darwin", &fakeMac{fails: sdk}, []string{"."}, "xcode-select"},
		"no simulator":    {"darwin", &fakeMac{}, []string{"."}, "xcodebuild -downloadPlatform iOS"},
		"no program":      {"darwin", &fakeMac{}, nil, "which program"},
		"two programs":    {"darwin", &fakeMac{}, []string{"./a", "./b"}, "one program"},
		"no such name":    {"darwin", &fakeMac{}, []string{"-name", "a/b", "."}, "no name"},
		"a name of signs": {"darwin", &fakeMac{}, []string{"-name", "!!", "."}, "no name"},
	}

	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			err := run(t.Context(), io.Discard, tt.goos, tt.mac, tt.args)

			require.ErrorContains(t, err, tt.want)
			assert.NotContains(t, strings.Join(tt.mac.ran, "\n"), "package-ios.sh")
		})
	}
}

func TestAProgramThatDoesNotBuildStartsNoSimulator(t *testing.T) {
	mac := &fakeMac{devices: on("iOS-27-3", pro), fails: "sh "}

	err := run(t.Context(), io.Discard, "darwin", mac, []string{"./examples/17-controls"})

	require.ErrorIs(t, err, errFake)
	assert.Equal(t, []string{sdk, list, build}, mac.ran)
}

func TestAProgramIsNamedAfterItsFolder(t *testing.T) {
	for folder, want := range map[string]string{
		"./examples/17-controls":     "controls",
		"./examples/40-point-lights": "point-lights",
		"./cmd/My Game":              "my-game",
		"./games/2048":               "2048",
	} {
		assert.Equal(t, want, nameOf(folder), folder)
	}
}
