// Package include holds the C headers of wgpu-native, and gives its licences to the tools
// that put its library in a program made for others.
package include

import "embed"

// Licences are wgpu-native's two, a file each.
//
//go:embed webgpu/LICENSE-wgpu-native.*
var Licences embed.FS
