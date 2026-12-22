//go:build cgo

package cases

import "github.com/lantervale/ember/foreign"

func flags() uint32 { return foreign.First | foreign.Second }
