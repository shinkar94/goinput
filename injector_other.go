//go:build !windows || !(386 || amd64)

package goinput

// New returns ErrUnsupported; only windows/amd64 and windows/386 can inject.
func New() (*Injector, error) { return nil, ErrUnsupported }

// Apply always returns ErrUnsupported.
func (in *Injector) Apply(batch []Event) error { return ErrUnsupported }

// Close is a no-op.
func (in *Injector) Close() error { return nil }

// Screen always returns ErrUnsupported.
func (in *Injector) Screen() (ScreenInfo, error) { return ScreenInfo{}, ErrUnsupported }

// CursorPos always returns ErrUnsupported.
func (in *Injector) CursorPos() (x, y int32, err error) { return 0, 0, ErrUnsupported }

// KeyState always returns ErrUnsupported.
func (in *Injector) KeyState(vk uint8) (bool, error) { return false, ErrUnsupported }
