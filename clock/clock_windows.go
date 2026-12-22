package clock

import (
	"syscall"
	"time"
	"unsafe"
)

//nolint:gochecknoglobals // the system's counter, and where this clock started on it
var (
	kernel32         = syscall.NewLazyDLL("kernel32.dll")
	queryCounter     = kernel32.NewProc("QueryPerformanceCounter")
	queryFrequency   = kernel32.NewProc("QueryPerformanceFrequency")
	counterFrequency = read(queryFrequency)
	startCount       = read(queryCounter)
	startTime        = time.Now()
)

// now is when the clock started and what the counter counted since: Add
// moves the time of day and the monotonic reading together.
func now() time.Time {
	ticks := read(queryCounter) - startCount

	return startTime.Add(elapsed(ticks, counterFrequency))
}

// read is the value proc writes. Neither call fails since Windows XP.
func read(proc *syscall.LazyProc) int64 {
	var value int64
	_, _, _ = proc.Call(uintptr(unsafe.Pointer(&value)))

	return value
}
