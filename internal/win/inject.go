//go:build windows && (386 || amd64)

package win

import (
	"fmt"
	"unsafe"
)

// callErr wraps a failed proc.Call into an error carrying the system cause.
func callErr(op string, r1 uintptr, lastErr error) error {
	if lastErr != nil {
		return fmt.Errorf("%s: %w", op, lastErr)
	}
	return fmt.Errorf("%s failed (0x%X)", op, r1)
}

func sendInput(inputs []input) error {
	if len(inputs) == 0 {
		return nil
	}
	got, _, lastErr := procSendInput.Call(
		uintptr(len(inputs)),
		uintptr(unsafe.Pointer(&inputs[0])),
		uintptr(unsafe.Sizeof(input{})),
	)
	if got != uintptr(len(inputs)) {
		return fmt.Errorf("sendinput injected %d of %d: %w", got, len(inputs), lastErr)
	}
	return nil
}

// mouseEvent builds one INPUT_MOUSE entry.
func mouseEvent(flags uint32, dx, dy int32, data uint32) input {
	var in input
	in.typ = inputMouse
	in.u.dwFlags = flags
	in.u.dx = dx
	in.u.dy = dy
	in.u.mouseData = data
	return in
}

// keyboardEvent builds one INPUT_KEYBOARD entry; pointer pun — a dereferenced copy loses the writes.
func keyboardEvent(scan uint16, flags uint32) input {
	var in input
	in.typ = inputKeyboard
	kb := (*keyboardInput)(unsafe.Pointer(&in.u))
	kb.wVk = 0
	kb.wScan = scan
	kb.dwFlags = flags
	return in
}

// moveAbsInput: dx/dy are quantized 0..65535, never pixels — Windows normalizes.
func moveAbsInput(x, y uint16) input {
	return mouseEvent(mouseeventfMove|mouseeventfAbsolute|mouseeventfVirtualdesk, int32(x), int32(y), 0)
}

// InjectMoveAbs moves to the quantized position over the virtual screen.
func InjectMoveAbs(x, y uint16) error {
	return sendInput([]input{moveAbsInput(x, y)})
}

// InjectMoveRel applies pointer-lock deltas in screen pixels.
func InjectMoveRel(dx, dy int16) error {
	return sendInput([]input{mouseEvent(mouseeventfMove, int32(dx), int32(dy), 0)})
}

// InjectButton presses/releases one mouse button (0 left, 1 right, 2 middle).
func InjectButton(button uint8, down bool) error {
	var downFlag uint32
	switch button {
	case 0:
		downFlag = mouseeventfLeftdown
	case 1:
		downFlag = mouseeventfRightdown
	case 2:
		downFlag = mouseeventfMiddledown
	default:
		return fmt.Errorf("unknown mouse button %d", button)
	}
	if !down {
		downFlag <<= 1 // each *_UP is its *_DOWN bit shifted once, winuser.h
	}
	return sendInput([]input{mouseEvent(downFlag, 0, 0, 0)})
}

// InjectWheel scrolls ticks notches (1 = one WHEEL_DELTA, sign = direction).
func InjectWheel(ticks int32) error {
	return sendInput([]input{mouseEvent(mouseeventfWheel, 0, 0, uint32(ticks*wheelDelta))})
}

// InjectKey emits one scan-code key event (VK is never injected).
func InjectKey(scan uint16, extended, up bool) error {
	flags := uint32(keyeventfScancode)
	if extended {
		flags |= keyeventfExtendedkey
	}
	if up {
		flags |= keyeventfKeyup
	}
	return sendInput([]input{keyboardEvent(scan, flags)})
}

// textInputInputs builds the KEYEVENTF_UNICODE down/up INPUT pair per unit.
func textInputInputs(units []uint16) []input {
	inputs := make([]input, 0, 2*len(units))
	for _, u := range units {
		inputs = append(inputs, keyboardEvent(u, keyeventfUnicode))
		inputs = append(inputs, keyboardEvent(u, keyeventfUnicode|keyeventfKeyup))
	}
	return inputs
}

// InjectText types UTF-16 units as UNICODE down/up pairs in one call.
func InjectText(units []uint16) error {
	return sendInput(textInputInputs(units))
}
