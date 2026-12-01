//go:build windows && (386 || amd64)

package win

import "unsafe"

// GetSystemMetrics indices, winuser.h (virtual screen = all monitors).
const (
	smXVirtualScreen  = 76 // SM_XVIRTUALSCREEN
	smYVirtualScreen  = 77 // SM_YVIRTUALSCREEN
	smCXVirtualScreen = 78 // SM_CXVIRTUALSCREEN
	smCYVirtualScreen = 79 // SM_CYVIRTUALSCREEN
)

type screenRect struct{ x, y, w, h int32 }

func getSystemMetrics(index int32) int32 {
	r, _, _ := procGetSystemMetrics.Call(uintptr(index))
	return int32(r)
}

func virtualScreen() screenRect {
	return screenRect{
		x: getSystemMetrics(smXVirtualScreen),
		y: getSystemMetrics(smYVirtualScreen),
		w: getSystemMetrics(smCXVirtualScreen),
		h: getSystemMetrics(smCYVirtualScreen),
	}
}

// VirtualScreen reports the virtual screen rect in physical pixels.
func VirtualScreen() (x, y, w, h int32) {
	vs := virtualScreen()
	return vs.x, vs.y, vs.w, vs.h
}

// CursorPos reads the current cursor position in physical pixels.
func CursorPos() (x, y int32, err error) {
	var pt POINT
	r1, _, lastErr := procGetCursorPos.Call(uintptr(unsafe.Pointer(&pt)))
	if r1 == 0 {
		return 0, 0, callErr("getcursorpos", r1, lastErr)
	}
	return pt.X, pt.Y, nil
}

// KeyState reports whether the virtual key is down (GetAsyncKeyState high bit).
func KeyState(vk uint8) bool {
	r, _, _ := procGetAsyncKeyState.Call(uintptr(vk))
	return uint16(r)&0x8000 != 0
}
