package goinput

import (
	"bytes"
	"encoding/binary"
	"errors"
	"runtime"
	"testing"
)

func mustMarshal(t *testing.T, batch []Event) []byte {
	t.Helper()
	b, err := Marshal(batch)
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}
	return b
}

func mustUnmarshal(t *testing.T, b []byte) []Event {
	t.Helper()
	events, err := Unmarshal(b)
	if err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	return events
}

// rawEnvelope builds a handcrafted envelope (seq 1) with optional header mutation.
func rawEnvelope(count uint16, events []byte, mutate func(hdr []byte)) []byte {
	hdr := make([]byte, envelopeSize)
	copy(hdr, wireMagic)
	hdr[4] = Version
	hdr[5] = 0
	binary.LittleEndian.PutUint16(hdr[6:8], 1) // seq
	binary.LittleEndian.PutUint16(hdr[8:10], count)
	if mutate != nil {
		mutate(hdr)
	}
	return append(hdr, events...)
}

func TestRoundtrip(t *testing.T) {
	tests := map[string]Event{
		"moveabs origin":    {Kind: KindMoveAbs, X: 0, Y: 0},
		"moveabs max":       {Kind: KindMoveAbs, X: 65535, Y: 65535},
		"moverel negative":  {Kind: KindMoveRel, DX: -32768, DY: 32767},
		"button right down": {Kind: KindButton, Button: ButtonRight, Down: true},
		"button middle up":  {Kind: KindButton, Button: ButtonMiddle},
		"wheel negative":    {Kind: KindWheel, Wheel: -3},
		"wheel large":       {Kind: KindWheel, Wheel: 1 << 30},
		"key plain":         {Kind: KindKey, VK: 0x1B, Scan: 0x01},
		"key extended":      {Kind: KindKey, VK: 0x25, Scan: 0x4B, Extended: true},
		"key up":            {Kind: KindKey, VK: 0x1B, Scan: 0x01, Up: true},
		"key ext up":        {Kind: KindKey, VK: 0x25, Scan: 0x4B, Extended: true, Up: true},
		"text ascii":        {Kind: KindText, Text: []uint16{'h', 'i'}},
		"text emoji":        {Kind: KindText, Text: []uint16{0xD83D, 0xDE00}}, // U+1F600 surrogate pair
		"text full 32":      {Kind: KindText, Text: units32()},
	}
	for name, want := range tests {
		t.Run(name, func(t *testing.T) {
			got := mustUnmarshal(t, mustMarshal(t, []Event{want}))
			if len(got) != 1 || !eventsEqual(got[0], want) {
				t.Fatalf("roundtrip: got %+v, want %+v", got, want)
			}
		})
	}
}

func units32() []uint16 {
	u := make([]uint16, maxTextUnits)
	for i := range u {
		u[i] = uint16(0x41 + i)
	}
	return u
}

// eventsEqual compares the full Event value including the Text slice.
func eventsEqual(a, b Event) bool {
	if a.Kind != b.Kind || a.X != b.X || a.Y != b.Y || a.DX != b.DX || a.DY != b.DY ||
		a.Button != b.Button || a.Down != b.Down || a.Wheel != b.Wheel ||
		a.VK != b.VK || a.Scan != b.Scan || a.Extended != b.Extended || a.Up != b.Up {
		return false
	}
	return bytes.Equal(u16bytes(a.Text), u16bytes(b.Text))
}

func u16bytes(u []uint16) []byte {
	out := make([]byte, 2*len(u))
	for i, v := range u {
		binary.LittleEndian.PutUint16(out[2*i:], v)
	}
	return out
}

func TestRoundtripMixedBatch(t *testing.T) {
	batch := []Event{
		{Kind: KindMoveAbs, X: 100, Y: 200},
		{Kind: KindMoveRel, DX: -3, DY: 4},
		{Kind: KindButton, Button: ButtonLeft, Down: true},
		{Kind: KindButton, Button: ButtonLeft},
		{Kind: KindWheel, Wheel: -2},
		{Kind: KindKey, VK: 0x41, Scan: 0x1E},
		{Kind: KindKey, VK: 0x41, Scan: 0x1E, Up: true},
		{Kind: KindText, Text: []uint16{0xD83D, 0xDE00}},
	}
	got := mustUnmarshal(t, mustMarshal(t, batch))
	if len(got) != len(batch) {
		t.Fatalf("decoded %d events, want %d", len(got), len(batch))
	}
	for i := range batch {
		if !eventsEqual(got[i], batch[i]) {
			t.Fatalf("event %d: got %+v, want %+v", i, got[i], batch[i])
		}
	}
}

func TestRoundtripFullBatch(t *testing.T) {
	batch := make([]Event, MaxBatch)
	for i := range batch {
		switch i % 6 {
		case 0:
			batch[i] = Event{Kind: KindMoveAbs, X: uint16(i), Y: uint16(65535 - i)}
		case 1:
			batch[i] = Event{Kind: KindMoveRel, DX: int16(i), DY: int16(-i)}
		case 2:
			batch[i] = Event{Kind: KindButton, Button: Button(uint8(i) % 3), Down: i%2 == 0}
		case 3:
			batch[i] = Event{Kind: KindWheel, Wheel: int32(i)}
		case 4:
			batch[i] = Event{Kind: KindKey, VK: uint8(i), Scan: uint16(i), Extended: i%2 == 0, Up: i%3 == 0}
		default:
			batch[i] = Event{Kind: KindText, Text: []uint16{uint16(0x41 + i%26)}}
		}
	}
	got := mustUnmarshal(t, mustMarshal(t, batch))
	if len(got) != MaxBatch {
		t.Fatalf("decoded %d events, want %d", len(got), MaxBatch)
	}
	for i := range batch {
		if !eventsEqual(got[i], batch[i]) {
			t.Fatalf("event %d: got %+v, want %+v", i, got[i], batch[i])
		}
	}
}

func TestSeqAdvisory(t *testing.T) {
	// seq is advisory: any value decodes; Marshal stamps its own.
	events := []byte{byte(KindWheel), 0x0A, 0x00, 0x00, 0x00}
	for _, seq := range []uint16{0, 1, 0xffff} {
		raw := rawEnvelope(1, events, func(hdr []byte) {
			binary.LittleEndian.PutUint16(hdr[6:8], seq)
		})
		got := mustUnmarshal(t, raw)
		if len(got) != 1 || got[0].Wheel != 10 {
			t.Fatalf("seq %d: got %+v", seq, got)
		}
	}
	b1 := mustMarshal(t, []Event{{Kind: KindWheel, Wheel: 1}})
	b2 := mustMarshal(t, []Event{{Kind: KindWheel, Wheel: 1}})
	copy(b1[6:8], b2[6:8])
	if !bytes.Equal(b1, b2) {
		t.Fatal("identical batches differ beyond the advisory seq field")
	}
}

func TestMarshalRejects(t *testing.T) {
	long := make([]uint16, maxTextUnits+1)
	tests := map[string][]Event{
		"empty batch":       {},
		"65 events":         make([]Event, MaxBatch+1),
		"unknown kind zero": {{Kind: Kind(0)}},
		"unknown kind 0x07": {{Kind: Kind(0x07)}},
		"button 3":          {{Kind: KindButton, Button: Button(3)}},
		"text empty":        {{Kind: KindText, Text: nil}},
		"text 33 units":     {{Kind: KindText, Text: long}},
		"text lone high":    {{Kind: KindText, Text: []uint16{0xD800}}},
		"text lone low":     {{Kind: KindText, Text: []uint16{0xDC00}}},
	}
	for name, batch := range tests {
		t.Run(name, func(t *testing.T) {
			_, err := Marshal(batch)
			if err == nil {
				t.Fatal("marshal accepted an invalid batch")
			}
			if !errors.Is(err, classifyMarshalError(batch)) {
				t.Fatalf("marshal error %v does not match the expected sentinel", err)
			}
		})
	}
}

func classifyMarshalError(batch []Event) error {
	switch {
	case len(batch) == 0:
		return ErrMalformed
	case len(batch) > MaxBatch:
		return ErrBatchTooLarge
	case batch[0].Kind == KindText:
		return ErrBadText
	default:
		return ErrMalformed
	}
}

func TestMarshalBatchTooLarge65(t *testing.T) {
	batch := make([]Event, MaxBatch+1)
	for i := range batch {
		batch[i] = Event{Kind: KindWheel, Wheel: 1}
	}
	_, err := Marshal(batch)
	if !errors.Is(err, ErrBatchTooLarge) {
		t.Fatalf("marshal 65 events: got %v, want ErrBatchTooLarge", err)
	}
}

func TestUnmarshalMalformedMatrix(t *testing.T) {
	good := mustMarshal(t, []Event{{Kind: KindMoveAbs, X: 1, Y: 2}})
	moveAbs := []byte{byte(KindMoveAbs), 0x10, 0x20, 0x30, 0x40}
	keyEv := []byte{byte(KindKey), 0x1B, 0x01, 0x00, 0x04} // flags bit2 set = unknown
	text33 := append([]byte{byte(KindText), maxTextUnits + 1}, make([]byte, 2*(maxTextUnits+1))...)

	tests := []struct {
		name string
		raw  []byte
		want error
	}{
		{"bad magic", rawEnvelope(1, moveAbs, func(hdr []byte) { hdr[0] = 'X' }), ErrBadMagic},
		{"bad magic tail", rawEnvelope(1, moveAbs, func(hdr []byte) { hdr[3] = 'Z' }), ErrBadMagic},
		{"version 0", rawEnvelope(1, moveAbs, func(hdr []byte) { hdr[4] = 0 }), ErrBadVersion},
		{"version 2", rawEnvelope(1, moveAbs, func(hdr []byte) { hdr[4] = 2 }), ErrBadVersion},
		{"flags nonzero", rawEnvelope(1, moveAbs, func(hdr []byte) { hdr[5] = 1 }), ErrMalformed},
		{"truncated header", good[:envelopeSize-1], ErrMalformed},
		{"three byte header", []byte("GIN"), ErrMalformed},
		{"empty input", nil, ErrMalformed},
		{"truncated body", rawEnvelope(2, moveAbs, nil), ErrMalformed},
		{"count zero", rawEnvelope(0, nil, nil), ErrMalformed},
		{"count 65", rawEnvelope(MaxBatch+1, moveAbs, nil), ErrBatchTooLarge},
		{"count exceeds remaining", rawEnvelope(5, moveAbs, nil), ErrMalformed},
		{"trailing garbage", append(append([]byte{}, good...), 0xff), ErrMalformed},
		{"unknown kind 0x07", rawEnvelope(1, []byte{0x07, 0, 0, 0, 0}, nil), ErrMalformed},
		{"kind zero", rawEnvelope(1, []byte{0x00, 0, 0, 0, 0}, nil), ErrMalformed},
		{"button value 3", rawEnvelope(1, []byte{byte(KindButton), 3, 1}, nil), ErrMalformed},
		{"button state 2", rawEnvelope(1, []byte{byte(KindButton), 0, 2}, nil), ErrMalformed},
		{"key unknown flag bits", rawEnvelope(1, keyEv, nil), ErrMalformed},
		{"text n zero", rawEnvelope(1, []byte{byte(KindText), 0}, nil), ErrBadText},
		{"text n 33", rawEnvelope(1, text33, nil), ErrBadText},
		{"text lone high surrogate", rawEnvelope(1, []byte{byte(KindText), 2, 0x00, 0xD8, 0x41, 0x00}, nil), ErrBadText},
		{"text lone low surrogate", rawEnvelope(1, []byte{byte(KindText), 1, 0x00, 0xDC}, nil), ErrBadText},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := Unmarshal(tt.raw)
			if err == nil {
				t.Fatal("unmarshal accepted malformed bytes")
			}
			if !errors.Is(err, tt.want) {
				t.Fatalf("got %v, want %v", err, tt.want)
			}
		})
	}
}

func TestSentinelsReachableViaErrorsIs(t *testing.T) {
	// Codec sentinels through real API paths.
	if _, err := Unmarshal([]byte("NOPE123456")); !errors.Is(err, ErrBadMagic) {
		t.Errorf("ErrBadMagic: got %v", err)
	}
	if _, err := Unmarshal(rawEnvelope(1, []byte{byte(KindWheel), 1, 0, 0, 0}, func(hdr []byte) { hdr[4] = 9 })); !errors.Is(err, ErrBadVersion) {
		t.Errorf("ErrBadVersion: got %v", err)
	}
	if _, err := Unmarshal(nil); !errors.Is(err, ErrMalformed) {
		t.Errorf("ErrMalformed: got %v", err)
	}
	if _, err := Marshal(make([]Event, MaxBatch+1)); !errors.Is(err, ErrBatchTooLarge) {
		t.Errorf("ErrBatchTooLarge: got %v", err)
	}
	if _, err := Marshal([]Event{{Kind: KindText, Text: []uint16{0xD800}}}); !errors.Is(err, ErrBadText) {
		t.Errorf("ErrBadText: got %v", err)
	}
	// ErrUnsupported has a producer only on targets without a SendInput path.
	if runtime.GOOS == "windows" && (runtime.GOARCH == "386" || runtime.GOARCH == "amd64") {
		t.Skip("supported target: ErrUnsupported has no producer here (covered on other targets)")
	}
	if _, err := New(); !errors.Is(err, ErrUnsupported) {
		t.Errorf("ErrUnsupported: got %v", err)
	}
}
