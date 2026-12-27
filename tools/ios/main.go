// Command ios runs a program written with ember in the iOS simulator, on a Mac with Xcode:
// it builds the app, starts a simulator if none runs, and shows what the program prints
// until Ctrl-C. Run it at the root of ember's clone:
//
//	go run ./tools/ios ./examples/17-controls
//
// No window opens without -window, and a simulator it started out of sight is shut down
// with the program. The options go before the program:
//
//	-window  show the simulator, which then stays open
//	-name    the app's name; without it, that of its folder, less a number before it
package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"regexp"
	"runtime"
	"strings"
)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()

	if err := run(ctx, os.Stdout, runtime.GOOS, shell{}, os.Args[1:]); err != nil {
		if !errors.Is(err, flag.ErrHelp) {
			fmt.Fprintln(os.Stderr, "ios:", err)
		}
		stop()
		os.Exit(1) //nolint:gocritic // stop has run
	}
}

// mac runs the commands of a Mac.
type mac interface {
	run(ctx context.Context, out io.Writer, args ...string) error
	output(ctx context.Context, args ...string) ([]byte, error)
}

type shell struct{}

func (shell) run(ctx context.Context, out io.Writer, args ...string) error {
	command := exec.CommandContext(ctx, args[0], args[1:]...) //nolint:gosec // the commands of this file
	command.Stdin = os.Stdin
	command.Stdout = out
	command.Stderr = os.Stderr
	if err := command.Run(); err != nil {
		return fmt.Errorf("%s: %w", strings.Join(args, " "), err)
	}

	return nil
}

func (shell) output(ctx context.Context, args ...string) ([]byte, error) {
	return exec.CommandContext(ctx, args[0], args[1:]...).Output() //nolint:gosec // the commands of this file
}

// order is what the arguments ask for.
type order struct {
	program string
	name    string
	window  bool
}

func (o order) app() string { return "dev.ember." + o.name }

func run(ctx context.Context, out io.Writer, goos string, m mac, args []string) error {
	o, err := asked(args)
	if err != nil {
		return err
	}
	if goos != "darwin" {
		return fmt.Errorf("the iOS simulator needs a Mac with Xcode, and this is %s", goos)
	}

	device, err := find(ctx, m)
	if err != nil {
		return err
	}

	_, _ = fmt.Fprintf(out, "building %s…\n", o.name)
	err = m.run(ctx, out, "sh", "internal/wgpu/scripts/package-ios.sh", o.program, o.name, "simulator")
	if err != nil {
		return err
	}

	if !device.runs() {
		_, _ = fmt.Fprintf(out, "starting %s…\n", device.Name)
		if !o.window {
			defer shutDown(ctx, out, m, device)
		}
		if err = start(ctx, out, m, device); err != nil {
			return err
		}
	}
	if o.window {
		if err = show(ctx, out, m); err != nil {
			return err
		}
	}

	return follow(ctx, out, m, device, o)
}

// find is the simulator to run in, or what this Mac lacks to have one.
func find(ctx context.Context, m mac) (simulator, error) {
	if _, err := m.output(ctx, "xcrun", "--sdk", "iphonesimulator", "--show-sdk-path"); err != nil {
		return simulator{}, errors.New("it needs Xcode, from the App Store; " +
			"the command line tools alone have no iOS. With Xcode there, choose it with:\n" +
			"\tsudo xcode-select -s /Applications/Xcode.app")
	}

	list, err := m.output(ctx, "xcrun", "simctl", "list", "-j", "devices")
	if err != nil {
		return simulator{}, fmt.Errorf("listing the simulators: %w", err)
	}

	return chosen(list)
}

func start(ctx context.Context, out io.Writer, m mac, device simulator) error {
	if err := m.run(ctx, out, "xcrun", "simctl", "boot", device.ID); err != nil {
		return err
	}

	return m.run(ctx, io.Discard, "xcrun", "simctl", "bootstatus", device.ID)
}

// shutDown stops the simulator, after a Ctrl-C too.
func shutDown(ctx context.Context, out io.Writer, m mac, device simulator) {
	_, _ = fmt.Fprintf(out, "shutting %s down\n", device.Name)
	if err := m.run(context.WithoutCancel(ctx), out, "xcrun", "simctl", "shutdown", device.ID); err != nil {
		_, _ = fmt.Fprintln(out, err)
	}
}

// show opens the simulators' window: DeviceHub since Xcode 27, Simulator before.
func show(ctx context.Context, out io.Writer, m mac) error {
	if m.run(ctx, out, "open", "-b", "com.apple.dt.Devices") == nil {
		return nil
	}

	return m.run(ctx, out, "open", "-b", "com.apple.iphonesimulator")
}

// follow installs the app, launches it and shows what it prints until it ends or ctx does.
func follow(ctx context.Context, out io.Writer, m mac, device simulator, o order) error {
	made := filepath.Join("dist", o.name+"-ios-simulator", o.name+".app")
	if err := m.run(ctx, out, "xcrun", "simctl", "install", device.ID, made); err != nil {
		return err
	}

	_, _ = fmt.Fprintf(out, "running %s in %s; Ctrl-C stops it\n", o.name, device.Name)
	err := m.run(
		ctx,
		out,
		"xcrun", "simctl", "launch", "--console-pty", "--terminate-running-process",
		device.ID,
		o.app(),
	)
	if err != nil && ctx.Err() == nil {
		return err
	}

	return nil
}

func asked(args []string) (order, error) {
	var o order
	flags := flag.NewFlagSet("ios", flag.ContinueOnError)
	flags.StringVar(&o.name, "name", "", "the app's name; without it, that of its folder, less a number before it")
	flags.BoolVar(&o.window, "window", false, "show the simulator, which then stays open")
	if err := flags.Parse(args); err != nil {
		return order{}, err
	}

	switch flags.NArg() {
	case 0:
		return order{}, errors.New("which program? Give its folder, such as ./examples/17-controls")
	case 1:
		o.program = flags.Arg(0)
	default:
		return order{}, fmt.Errorf("one program at a time, not %q; options go before it", flags.Args())
	}

	if o.name == "" {
		folder, err := filepath.Abs(o.program)
		if err != nil {
			return order{}, err
		}
		o.name = nameOf(folder)
	}
	if !plainName.MatchString(o.name) {
		return order{}, fmt.Errorf("%q is no name for an app: give one of letters, digits and - with -name", o.name)
	}

	return o, nil
}

var (
	// plainName is a name that is part of an app's identifier as it stands.
	plainName  = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9-]*$`)
	numbered   = regexp.MustCompile(`^[0-9]+-`)
	notInNames = regexp.MustCompile(`[^a-z0-9]+`)
)

// nameOf is the app's name for a program's folder: "controls" for examples/17-controls.
func nameOf(folder string) string {
	name := strings.ToLower(filepath.Base(folder))
	name = numbered.ReplaceAllString(name, "")

	return strings.Trim(notInNames.ReplaceAllString(name, "-"), "-")
}
