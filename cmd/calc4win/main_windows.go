// Command calc4win is a calculator for Windows with numbers of any size.
package main

import (
	"fmt"
	"os"
	"runtime"
	"runtime/debug"
	"strings"

	"github.com/maussoft/calc4win/internal/diag"
	"github.com/maussoft/calc4win/internal/ui"
	"github.com/maussoft/calc4win/internal/update"
	wui "github.com/rodrigocfd/windigo/ui"
)

// version is set at build time by release.sh (-ldflags -X main.version=...).
var version = "dev"

func main() {
	runtime.LockOSThread() // the Win32 GUI is single-threaded
	diag.Start("calc4win", version, update.Verify)

	defer func() {
		if r := recover(); r != nil {
			diag.Crash(r, debug.Stack())
			wui.MsgError(nil, "calc4win", "calc4win crashed", fmt.Sprintf("%v\n\n%s", r, debug.Stack()))
			os.Exit(2)
		}
	}()

	var opts ui.Options
	for _, arg := range os.Args[1:] {
		switch strings.ToLower(arg) {
		case "--demo", "/demo":
			opts.Demo = true
		}
	}
	diag.Exit(ui.Run(version, opts))
}
