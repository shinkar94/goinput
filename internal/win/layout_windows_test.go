//go:build windows && (386 || amd64)

package win

import (
	"runtime"
	"testing"
	"unsafe"
)

func TestInputLayout(t *testing.T) {
	want, ok := layoutExpectations[runtime.GOARCH]
	if !ok {
		t.Skipf("no layout expectation for windows/%s", runtime.GOARCH)
	}
	var in input
	if got := unsafe.Sizeof(in); got != want.size {
		t.Errorf("sizeof(input) = %d, want %d", got, want.size)
	}
	if got := unsafe.Offsetof(in.u); got != want.uoff {
		t.Errorf("offsetof(input.u) = %d, want %d", got, want.uoff)
	}
	if got := unsafe.Sizeof(keyboardInput{}); got > unsafe.Sizeof(mouseInput{}) {
		t.Errorf("keyboardInput (%d) outgrows the mouseInput union slot (%d)", got, unsafe.Sizeof(mouseInput{}))
	}
}

func TestCheckInputLayout(t *testing.T) {
	if err := CheckInputLayout(); err != nil {
		t.Fatalf("CheckInputLayout: %v", err)
	}
}
