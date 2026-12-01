//go:build windows && (386 || amd64)

package win

import (
	"testing"
	"unsafe"
)

// Pun regression lock: keyboardEvent must write fields through the pointer.
func TestKeyboardEventUnionPun(t *testing.T) {
	got := keyboardEvent(0x64, keyeventfScancode|keyeventfExtendedkey)
	if got.typ != inputKeyboard {
		t.Fatalf("typ = %d, want %d (INPUT_KEYBOARD)", got.typ, inputKeyboard)
	}
	kb := (*keyboardInput)(unsafe.Pointer(&got.u)) // read back through the same pun
	if kb.wVk != 0 {
		t.Errorf("wVk = %#04x, want 0 (injection is scan-code only)", kb.wVk)
	}
	if kb.wScan != 0x64 {
		t.Errorf("wScan = %#04x, want 0x64", kb.wScan)
	}
	if kb.dwFlags != keyeventfScancode|keyeventfExtendedkey {
		t.Errorf("dwFlags = %#04x, want SCANCODE|EXTENDEDKEY", kb.dwFlags)
	}
}

// Locks the InjectText layout: one UNICODE down/up pair per unit, no injection.
func TestTextInputInputs(t *testing.T) {
	units := []uint16{0xD83D, 0xDE00} // U+1F600 surrogate pair
	got := textInputInputs(units)
	if len(got) != 2*len(units) {
		t.Fatalf("len(inputs) = %d, want %d (one down/up pair per unit)", len(got), 2*len(units))
	}
	for i, in := range got {
		if in.typ != inputKeyboard {
			t.Fatalf("input %d: typ = %d, want %d (INPUT_KEYBOARD)", i, in.typ, inputKeyboard)
		}
		kb := (*keyboardInput)(unsafe.Pointer(&in.u))
		wantFlags := uint32(keyeventfUnicode)
		if i%2 == 1 {
			wantFlags |= keyeventfKeyup
		}
		if kb.wVk != 0 {
			t.Errorf("input %d: wVk = %#04x, want 0", i, kb.wVk)
		}
		if kb.wScan != units[i/2] {
			t.Errorf("input %d: wScan = %#04x, want %#04x", i, kb.wScan, units[i/2])
		}
		if kb.dwFlags != wantFlags {
			t.Errorf("input %d: dwFlags = %#04x, want UNICODE|KEYUP for odd, UNICODE for even", i, kb.dwFlags)
		}
	}
}
