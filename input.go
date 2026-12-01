// Package goinput decodes GINP input-event batches and injects them via SendInput on Windows.
package goinput

import "errors"

// Version is the GINP wire protocol version.
const Version = 1

// MaxBatch is the wire batch-size limit.
const MaxBatch = 64

// Kind is a wire event type tag; values are the on-wire type bytes.
type Kind uint8

// Wire event kinds.
const (
	KindMoveAbs Kind = 0x01
	KindMoveRel Kind = 0x02
	KindButton  Kind = 0x03
	KindWheel   Kind = 0x04
	KindKey     Kind = 0x05
	KindText    Kind = 0x06
)

// Button is a mouse button (wire value 0 left, 1 right, 2 middle).
type Button uint8

// Mouse buttons.
const (
	ButtonLeft   Button = 0
	ButtonRight  Button = 1
	ButtonMiddle Button = 2
)

// Event is one input event; used fields depend on Kind.
type Event struct {
	Kind Kind
	// X, Y: MoveAbs content-rect position, 0..65535.
	X, Y uint16
	// DX, DY: MoveRel screen-pixel deltas (pointer lock).
	DX, DY int16
	Button Button
	Down   bool
	// Wheel: notches, 1 = one WHEEL_DELTA (120); sign = direction.
	Wheel int32
	// VK: virtual key for verification/logging; injection uses Scan.
	VK uint8
	// Scan: set-1 scan code.
	Scan uint16
	// Extended: KEYEVENTF_EXTENDEDKEY.
	Extended bool
	// Up: keyup.
	Up bool
	// Text: UTF-16 units, 1..32, no lone surrogates.
	Text []uint16
}

// Sentinel errors; branch with errors.Is.
var (
	// ErrBadMagic: envelope magic mismatch.
	ErrBadMagic = errors.New("goinput: bad magic")
	// ErrBadVersion: envelope version != Version.
	ErrBadVersion = errors.New("goinput: unsupported protocol version")
	// ErrMalformed: structural violation (flags, truncation, count, kind, button).
	ErrMalformed = errors.New("goinput: malformed batch")
	// ErrBatchTooLarge: more than MaxBatch events.
	ErrBatchTooLarge = errors.New("goinput: batch exceeds 64 events")
	// ErrBadText: text length outside 1..32 or a lone surrogate.
	ErrBadText = errors.New("goinput: invalid utf-16 text payload")
	// ErrUnsupported: no injection path on this target (windows/amd64, windows/386).
	ErrUnsupported = errors.New("goinput: injection requires windows/amd64 or windows/386")
)

// ScreenInfo is the virtual screen rectangle in physical pixels.
type ScreenInfo struct{ X, Y, W, H int32 }

// Injector injects decoded batches in order; one goroutine, no concurrent Apply.
type Injector struct{}
