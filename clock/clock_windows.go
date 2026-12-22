package clock

import (
	"syscall"
	"time"
	"unsafe"
)

//nolint:gochecknoglobals // the system's counter, and where this clock started on it
var (
	kernel32         = syscall.NewLazyDLL("kernel32.dll")
	queryCounter     = kernel32.NewProc("QueryPerformanceCounter").Addr()
	queryFrequency   = kernel32.NewProc("QueryPerformanceFrequency").Addr()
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

// read is the value the system's call at address writes. Neither call
// fails since Windows XP. It goes through SyscallN, as LazyProc.Call puts
// the value and its arguments on the heap.
func read(address uintptr) int64 {
	var value int64
	_, _, _ = syscall.SyscallN(address, uintptr(unsafe.Pointer(&value)))

	return value
}
