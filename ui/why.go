package ui

import (
	"fmt"
	"os"
	"runtime"
	"strings"
)

// why prints, for a measure alone, what a framed Document of more than 100 elements does.
func (d *Document) why(format string, args ...any) {
	if d.framed == nil {
		return
	}
	fmt.Fprintf(os.Stderr, "WHY %d %p "+format+"\n", append([]any{d.painted, d}, args...)...)
}

// caller is the functions of ui that led here.
func caller() string {
	pcs := make([]uintptr, 12)
	frames := runtime.CallersFrames(pcs[:runtime.Callers(2, pcs)])
	var names []string
	for {
		f, more := frames.Next()
		names = append(names, f.Function[strings.LastIndex(f.Function, ".")+1:])
		if !more || len(names) == 5 {
			break
		}
	}

	return strings.Join(names, "<")
}
