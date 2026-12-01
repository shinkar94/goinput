//go:build windows && (386 || amd64)

package win

import (
	"fmt"
	"runtime"
	"unsafe"
)

// Win32 structures; layout must match the native ABI on amd64 and 386.

// POINT is Win32 POINT (windef.h).
type POINT struct {
	X, Y int32
}

// mouseInput is MOUSEINPUT — the largest INPUT union member on both arches.
type mouseInput struct {
	dx, dy      int32
	mouseData   uint32
	dwFlags     uint32
	time        uint32
	dwExtraInfo uintptr
}

// keyboardInput is KEYBDINPUT — pun target, smaller than mouseInput.
type keyboardInput struct {
	wVk         uint16
	wScan       uint16
	dwFlags     uint32
	time        uint32
	dwExtraInfo uintptr
}

// input mirrors Win32 INPUT; the union slot holds mouseInput.
type input struct {
	typ uint32
	u   mouseInput
}

// layoutExpectations pins per-arch INPUT sizeof/union offset.
var layoutExpectations = map[string]struct {
	size uintptr
	uoff uintptr
}{
	"amd64": {size: 40, uoff: 8},
	"386":   {size: 28, uoff: 4},
}

// CheckInputLayout reports INPUT layout drift for the running arch.
func CheckInputLayout() error {
	want, ok := layoutExpectations[runtime.GOARCH]
	if !ok {
		return fmt.Errorf("no layout expectation for windows/%s", runtime.GOARCH)
	}
	var in input
	if got := unsafe.Sizeof(in); got != want.size {
		return fmt.Errorf("sizeof(input) = %d, want %d", got, want.size)
	}
	if got := unsafe.Offsetof(in.u); got != want.uoff {
		return fmt.Errorf("offsetof(input.u) = %d, want %d", got, want.uoff)
	}
	if unsafe.Sizeof(mouseInput{}) < unsafe.Sizeof(keyboardInput{}) {
		return fmt.Errorf("keyboardinput (%d) outgrows mouseinput (%d): union slot unsafe",
			unsafe.Sizeof(keyboardInput{}), unsafe.Sizeof(mouseInput{}))
	}
	return nil
}
