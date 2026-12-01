//go:build windows && (386 || amd64)

// Default suite: New() builds a real Injector (probe + DPI only); Apply sees only nil/empty batches.
package goinput

import (
	"testing"

	"github.com/shinkar94/goinput/internal/win"
)

// TestInputLayout re-checks the INPUT mirror via win.CheckInputLayout.
func TestInputLayout(t *testing.T) {
	if err := win.CheckInputLayout(); err != nil {
		t.Fatalf("input layout: %v", err)
	}
}

func TestScreenReadable(t *testing.T) {
	in, err := New()
	if err != nil {
		t.Fatalf("new: %v", err)
	}
	si, err := in.Screen()
	if err != nil {
		t.Skipf("screen metrics unavailable: %v", err)
	}
	if si.W <= 0 || si.H <= 0 {
		t.Fatalf("degenerate screen: %+v", si)
	}
}

func TestCursorPosReadable(t *testing.T) {
	in, err := New()
	if err != nil {
		t.Fatalf("new: %v", err)
	}
	x, y, err := in.CursorPos()
	if err != nil {
		t.Skipf("cursor position unavailable: %v", err)
	}
	_ = x
	_ = y
}

func TestApplyEmptyBatchNoop(t *testing.T) {
	in, err := New()
	if err != nil {
		t.Fatalf("new: %v", err)
	}
	if err := in.Apply(nil); err != nil {
		t.Fatalf("apply nil: %v", err)
	}
	if err := in.Apply([]Event{}); err != nil {
		t.Fatalf("apply empty: %v", err)
	}
}

func TestCloseNoop(t *testing.T) {
	in, err := New()
	if err != nil {
		t.Fatalf("new: %v", err)
	}
	if err := in.Close(); err != nil {
		t.Fatalf("close: %v", err)
	}
}
