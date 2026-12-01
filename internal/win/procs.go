//go:build windows && (386 || amd64)

// Package win wraps the user32 input-injection syscalls.
package win

import (
	"fmt"
	"syscall"
)

var (
	user32 = syscall.NewLazyDLL("user32.dll")

	procSendInput                     = user32.NewProc("SendInput")
	procGetCursorPos                  = user32.NewProc("GetCursorPos")
	procGetAsyncKeyState              = user32.NewProc("GetAsyncKeyState")
	procGetSystemMetrics              = user32.NewProc("GetSystemMetrics")
	procSetProcessDpiAwarenessContext = user32.NewProc("SetProcessDpiAwarenessContext")
	procSetProcessDPIAware            = user32.NewProc("SetProcessDPIAware")
)

// Event flags and constants, winuser.h.
const (
	mouseeventfMove        = 0x0001 // MOUSEEVENTF_MOVE
	mouseeventfLeftdown    = 0x0002 // MOUSEEVENTF_LEFTDOWN
	mouseeventfLeftup      = 0x0004 // MOUSEEVENTF_LEFTUP
	mouseeventfRightdown   = 0x0008 // MOUSEEVENTF_RIGHTDOWN
	mouseeventfRightup     = 0x0010 // MOUSEEVENTF_RIGHTUP
	mouseeventfMiddledown  = 0x0020 // MOUSEEVENTF_MIDDLEDOWN
	mouseeventfMiddleup    = 0x0040 // MOUSEEVENTF_MIDDLEUP
	mouseeventfWheel       = 0x0800 // MOUSEEVENTF_WHEEL
	mouseeventfVirtualdesk = 0x4000 // MOUSEEVENTF_VIRTUALDESK
	mouseeventfAbsolute    = 0x8000 // MOUSEEVENTF_ABSOLUTE

	keyeventfExtendedkey = 0x0001 // KEYEVENTF_EXTENDEDKEY
	keyeventfKeyup       = 0x0002 // KEYEVENTF_KEYUP
	keyeventfUnicode     = 0x0004 // KEYEVENTF_UNICODE
	keyeventfScancode    = 0x0008 // KEYEVENTF_SCANCODE

	inputMouse    = 0 // INPUT_MOUSE
	inputKeyboard = 1 // INPUT_KEYBOARD

	wheelDelta = 120 // WHEEL_DELTA
)

// Probe verifies the user32 injection entry points resolve.
func Probe() error {
	for _, p := range []*syscall.LazyProc{
		procSendInput, procGetCursorPos, procGetAsyncKeyState,
		procGetSystemMetrics, procSetProcessDPIAware,
	} {
		if err := p.Find(); err != nil {
			return fmt.Errorf("user32: %w", err)
		}
	}
	return nil
}
