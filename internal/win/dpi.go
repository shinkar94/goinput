//go:build windows && (386 || amd64)

package win

import "sync"

// dpiOnce: DPI awareness once per process; failures ignored (injection still works virtualized).
var dpiOnce sync.Once

// DPI_AWARENESS_CONTEXT_PER_MONITOR_AWARE_V2 = (HANDLE)-4.
const dpiAwarePerMonV2 = ^uintptr(3)

func ensureDPIAware() {
	dpiOnce.Do(func() {
		if procSetProcessDpiAwarenessContext.Find() == nil {
			procSetProcessDpiAwarenessContext.Call(dpiAwarePerMonV2)
			return
		}
		procSetProcessDPIAware.Call()
	})
}

// EnsureDPIAware makes the process DPI-aware once per process.
func EnsureDPIAware() { ensureDPIAware() }
