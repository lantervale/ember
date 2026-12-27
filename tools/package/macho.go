package main

import (
	"debug/macho"
	"fmt"
)

// The two load commands of a Mach-O file that say the first macOS it runs on, and where in
// each the version stands.
const (
	versionMinCommand   = 0x24
	versionMinAt        = 8
	buildVersionCommand = 0x32
	buildVersionAt      = 12
)

// runsOnOldest is an error for a file that needs a later macOS than the app says it does.
func runsOnOldest(files ...string) error {
	for _, file := range files {
		needs, err := oldestFor(file)
		if err != nil {
			return err
		}
		if needs > versionOf(11, 0) {
			return fmt.Errorf("%s needs macOS %d.%d, later than %s", file, needs>>16, needs>>8&0xff, oldestMacOS)
		}
	}
	return nil
}

// versionOf is a version as a Mach-O file writes it: 16 bits, then 8 and 8.
func versionOf(major, minor uint32) uint32 { return major<<16 | minor<<8 }

// oldestFor is the first macOS the Mach-O file at path runs on.
func oldestFor(path string) (uint32, error) {
	f, err := macho.Open(path)
	if err != nil {
		return 0, fmt.Errorf("%s: %w", path, err)
	}
	defer func() { _ = f.Close() }()

	for _, load := range f.Loads {
		raw := load.Raw()
		if len(raw) < buildVersionAt+4 {
			continue
		}
		switch f.ByteOrder.Uint32(raw) {
		case versionMinCommand:
			return f.ByteOrder.Uint32(raw[versionMinAt:]), nil
		case buildVersionCommand:
			return f.ByteOrder.Uint32(raw[buildVersionAt:]), nil
		}
	}
	return 0, fmt.Errorf("%s does not say which macOS it needs", path)
}
