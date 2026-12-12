//go:build linux && !android

package linux

import (
	"fmt"
	"os"
	"os/exec"
	"runtime"
	"strconv"
	"time"
)

// diagDumpHang prints every goroutine and every native thread's C frames when a GTK step has not finished, then reports whether and when it finishes.
func diagDumpHang(start time.Time, finished chan struct{}) {
	fmt.Fprintf(os.Stderr, "\n==== NSGO-DIAG step still running after %v ====\n", time.Since(start))
	buf := make([]byte, 1<<22)
	n := runtime.Stack(buf, true)
	fmt.Fprintf(os.Stderr, "==== NSGO-DIAG goroutines ====\n%s\n", buf[:n])
	out, err := exec.Command("timeout", "60", "gdb", "-p", strconv.Itoa(os.Getpid()), "-batch", "-nx",
		"-ex", "set pagination off", "-ex", "thread apply all bt 40").CombinedOutput()
	fmt.Fprintf(os.Stderr, "==== NSGO-DIAG gdb (%v) ====\n%s\n==== NSGO-DIAG end ====\n", err, out)
	go func() {
		select {
		case <-finished:
			fmt.Fprintf(os.Stderr, "==== NSGO-DIAG step finished after %v ====\n", time.Since(start))
		case <-time.After(90 * time.Second):
			fmt.Fprintf(os.Stderr, "==== NSGO-DIAG step still blocked after %v ====\n", time.Since(start))
		}
	}()
}
