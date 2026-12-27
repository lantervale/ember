package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"strconv"
	"strings"
)

var (
	errNoRuntime = errors.New("there is no iOS simulator on this Mac; get one, several GB, with:\n" +
		"\txcodebuild -downloadPlatform iOS")
	errNoIPhone = errors.New("no simulator is an iPhone; make one with:\n" +
		"\txcrun simctl create \"iPhone 17\" \"iPhone 17\"")
)

// simulator is a device as simctl lists it.
type simulator struct {
	ID        string `json:"udid"`
	Name      string `json:"name"`
	State     string `json:"state"`
	Available bool   `json:"isAvailable"`
}

func (s simulator) runs() bool { return s.State == "Booted" }

func (s simulator) isIPhone() bool { return strings.HasPrefix(s.Name, "iPhone") }

// chosen is the simulator a program runs in, of those in list, simctl's own: the one that
// runs, else the first iPhone of the newest iOS.
func chosen(list []byte) (simulator, error) {
	var listed struct {
		Devices map[string][]simulator `json:"devices"`
	}
	if err := json.Unmarshal(list, &listed); err != nil {
		return simulator{}, fmt.Errorf("reading simctl's list: %w", err)
	}

	devices := newestFirst(listed.Devices)
	if len(devices) == 0 {
		return simulator{}, errNoRuntime
	}
	if i := slices.IndexFunc(devices, simulator.runs); i >= 0 {
		return devices[i], nil
	}
	if i := slices.IndexFunc(devices, simulator.isIPhone); i >= 0 {
		return devices[i], nil
	}

	return simulator{}, errNoIPhone
}

// newestFirst is the devices of iOS that can start, those of the newest version first.
func newestFirst(byRuntime map[string][]simulator) []simulator {
	type runtime struct {
		version []int
		devices []simulator
	}

	var runtimes []runtime
	for id, devices := range byRuntime {
		version, isIOS := versionOf(id)
		if isIOS {
			runtimes = append(runtimes, runtime{version: version, devices: devices})
		}
	}
	slices.SortFunc(runtimes, func(a, b runtime) int { return slices.Compare(b.version, a.version) })

	var all []simulator
	for _, r := range runtimes {
		for _, device := range r.devices {
			if device.Available {
				all = append(all, device)
			}
		}
	}

	return all
}

// versionOf reads "com.apple.CoreSimulator.SimRuntime.iOS-27-3" as 27, 3; false for a
// watch's or a television's.
func versionOf(runtime string) ([]int, bool) {
	_, numbers, isIOS := strings.Cut(runtime, ".iOS-")
	if !isIOS {
		return nil, false
	}

	var version []int
	for part := range strings.SplitSeq(numbers, "-") {
		number, err := strconv.Atoi(part)
		if err != nil {
			return nil, false
		}
		version = append(version, number)
	}

	return version, true
}
