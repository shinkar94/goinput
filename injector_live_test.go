//go:build windows && (386 || amd64)

// Live tests move the real cursor, type and scroll into whatever window has focus.
// Opt in with GOINPUT_LIVE=1 on a stand-alone machine only; skipped on CI and headless desktops.
package goinput

import (
	"os"
	"testing"
	"time"
)

const (
	vkF13   = 0x7C // VK_F13: unbound by apps, safe to tap
	scanF13 = 0x64
)

// liveInjector runs the skip guard chain and returns an Injector for real injection.
func liveInjector(t *testing.T) *Injector {
	t.Helper()
	if os.Getenv("GOINPUT_LIVE") != "1" {
		t.Skip("GOINPUT_LIVE != 1: live injection disabled")
	}
	if os.Getenv("GITHUB_ACTIONS") != "" {
		t.Skip("GITHUB_ACTIONS set: refusing to move the host cursor")
	}
	in, err := New()
	if err != nil {
		t.Skipf("injector unavailable: %v", err)
	}
	if _, _, err := in.CursorPos(); err != nil {
		t.Skipf("non-interactive desktop: %v", err)
	}
	return in
}

func pollUntil(t *testing.T, timeout time.Duration, cond func() bool) bool {
	t.Helper()
	deadline := time.Now().Add(timeout)
	for {
		if cond() {
			return true
		}
		if time.Now().After(deadline) {
			return false
		}
		time.Sleep(5 * time.Millisecond)
	}
}

// quantInverse maps a pixel to the 0..65535 content-rect coordinate, round-to-nearest — never raw pixels.
func quantInverse(p, origin, extent int32) uint16 {
	if extent <= 0 {
		return 0
	}
	v := ((int64(p-origin) * 65535) + int64(extent)/2) / int64(extent)
	switch {
	case v < 0:
		return 0
	case v > 65535:
		return uint16(65535)
	}
	return uint16(v)
}

// quantForward mirrors the Win32 VIRTUALDESK normalization for the expected pixel.
func quantForward(v uint16, origin, extent int32) int32 {
	return origin + int32((uint32(v)*uint32(extent)+32767)/65535)
}

func TestLiveMoveAbsRoundtrip(t *testing.T) {
	in := liveInjector(t)
	ox, oy, err := in.CursorPos()
	if err != nil {
		t.Skipf("cursor position unavailable: %v", err)
	}
	scr, err := in.Screen()
	if err != nil {
		t.Skipf("screen metrics unavailable: %v", err)
	}
	const (
		box      = 16 // px box around the original position
		margin   = 8  // px keep-out from the virtual screen edge
		tol      = 2  // px injection tolerance
		readback = 200 * time.Millisecond
	)
	clamp := func(p, lo, hi int32) int32 {
		if p < lo {
			return lo
		}
		if p > hi {
			return hi
		}
		return p
	}
	targets := [][2]int32{
		{ox - box, oy - box}, {ox + box, oy - box},
		{ox - box, oy + box}, {ox + box, oy + box},
		{ox, oy},
	}
	for i, tgt := range targets {
		tx := clamp(tgt[0], scr.X+margin, scr.X+scr.W-margin)
		ty := clamp(tgt[1], scr.Y+margin, scr.Y+scr.H-margin)
		ux := quantInverse(tx, scr.X, scr.W)
		uy := quantInverse(ty, scr.Y, scr.H)
		if err := in.Apply([]Event{{Kind: KindMoveAbs, X: ux, Y: uy}}); err != nil {
			t.Fatalf("move %d: apply: %v", i, err)
		}
		ex, ey := quantForward(ux, scr.X, scr.W), quantForward(uy, scr.Y, scr.H)
		if !pollUntil(t, readback, func() bool {
			x, y, err := in.CursorPos()
			return err == nil && abs32(x-ex) <= tol && abs32(y-ey) <= tol
		}) {
			x, y, err := in.CursorPos()
			t.Fatalf("move %d: cursor at (%d,%d), want (%d,%d) +/- %d px (readback err %v)", i, x, y, ex, ey, tol, err)
		}
	}
	// Restore the original cursor position and verify the restore landed.
	ux, uy := quantInverse(ox, scr.X, scr.W), quantInverse(oy, scr.Y, scr.H)
	if err := in.Apply([]Event{{Kind: KindMoveAbs, X: ux, Y: uy}}); err != nil {
		t.Fatalf("restore: apply: %v", err)
	}
	ex, ey := quantForward(ux, scr.X, scr.W), quantForward(uy, scr.Y, scr.H)
	if !pollUntil(t, readback, func() bool {
		x, y, err := in.CursorPos()
		return err == nil && abs32(x-ex) <= tol && abs32(y-ey) <= tol
	}) {
		x, y, err := in.CursorPos()
		t.Fatalf("restore: cursor at (%d,%d), want (%d,%d) +/- %d px (readback err %v)", x, y, ex, ey, tol, err)
	}
}

func abs32(v int32) int32 {
	if v < 0 {
		return -v
	}
	return v
}

func TestLiveKeyF13(t *testing.T) {
	in := liveInjector(t)
	const readback = 200 * time.Millisecond
	if err := in.Apply([]Event{{Kind: KindKey, VK: vkF13, Scan: scanF13}}); err != nil {
		t.Fatalf("press: apply: %v", err)
	}
	if !pollUntil(t, readback, func() bool {
		down, err := in.KeyState(vkF13)
		return err == nil && down
	}) {
		t.Fatalf("F13 not observed down within %s", readback)
	}
	if err := in.Apply([]Event{{Kind: KindKey, VK: vkF13, Scan: scanF13, Up: true}}); err != nil {
		t.Fatalf("release: apply: %v", err)
	}
	if !pollUntil(t, readback, func() bool {
		down, err := in.KeyState(vkF13)
		return err == nil && !down
	}) {
		t.Fatalf("F13 still observed down within %s", readback)
	}
}

func TestLiveWheelInjectOnly(t *testing.T) {
	in := liveInjector(t)
	// Wheel has no programmatic readback; confirm the scroll by eye.
	if err := in.Apply([]Event{{Kind: KindWheel, Wheel: 3}}); err != nil {
		t.Fatalf("apply: %v", err)
	}
}
