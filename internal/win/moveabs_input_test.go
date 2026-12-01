//go:build windows && (386 || amd64)

package win

import "testing"

// Regression lock: moveAbsInput must submit dx/dy as quantized 0..65535, never pixels.
func TestMoveAbsInput(t *testing.T) {
	got := moveAbsInput(1638, 482)
	if got.typ != inputMouse {
		t.Fatalf("typ = %d, want %d (INPUT_MOUSE)", got.typ, inputMouse)
	}
	if got.u.dwFlags != mouseeventfMove|mouseeventfAbsolute|mouseeventfVirtualdesk {
		t.Errorf("dwFlags = %#04x, want MOVE|ABSOLUTE|VIRTUALDESK", got.u.dwFlags)
	}
	// dx/dy are 0..65535, never pixels.
	if got.u.dx != 1638 {
		t.Errorf("dx = %d, want 1638 (quantized coordinate, not pixels)", got.u.dx)
	}
	if got.u.dy != 482 {
		t.Errorf("dy = %d, want 482 (quantized coordinate, not pixels)", got.u.dy)
	}
	if got.u.mouseData != 0 {
		t.Errorf("mouseData = %d, want 0", got.u.mouseData)
	}
}
