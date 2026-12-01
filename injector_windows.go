//go:build windows && (386 || amd64)

package goinput

import (
	"fmt"

	"github.com/shinkar94/goinput/internal/win"
)

// New builds an Injector: probes user32 and makes the process DPI-aware.
func New() (*Injector, error) {
	if err := win.Probe(); err != nil {
		return nil, fmt.Errorf("injector: %w", err)
	}
	win.EnsureDPIAware()
	return &Injector{}, nil
}

// Apply injects the batch in order, one SendInput call per event.
func (in *Injector) Apply(batch []Event) error {
	for i := range batch {
		var err error
		switch e := &batch[i]; e.Kind {
		case KindMoveAbs:
			err = win.InjectMoveAbs(e.X, e.Y)
		case KindMoveRel:
			err = win.InjectMoveRel(e.DX, e.DY)
		case KindButton:
			err = win.InjectButton(uint8(e.Button), e.Down)
		case KindWheel:
			err = win.InjectWheel(e.Wheel)
		case KindKey:
			err = win.InjectKey(e.Scan, e.Extended, e.Up)
		case KindText:
			err = win.InjectText(e.Text)
		default:
			err = fmt.Errorf("%w: kind %#x", ErrMalformed, e.Kind)
		}
		if err != nil {
			return fmt.Errorf("event %d: %w", i, err)
		}
	}
	return nil
}

// Close is a no-op.
func (in *Injector) Close() error { return nil }

// Screen reports the virtual screen rect in physical pixels.
func (in *Injector) Screen() (ScreenInfo, error) {
	x, y, w, h := win.VirtualScreen()
	if w <= 0 || h <= 0 {
		return ScreenInfo{}, fmt.Errorf("virtual screen %dx%d: degenerate metrics", w, h)
	}
	return ScreenInfo{X: x, Y: y, W: w, H: h}, nil
}

// CursorPos reads the current cursor position in physical pixels.
func (in *Injector) CursorPos() (x, y int32, err error) {
	return win.CursorPos()
}

// KeyState reports whether the virtual key is currently held down.
func (in *Injector) KeyState(vk uint8) (bool, error) {
	return win.KeyState(vk), nil
}
