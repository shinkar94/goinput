package goinput

import (
	"encoding/binary"
	"fmt"
	"sync/atomic"
)

// Wire format (frozen, little-endian): GINP envelope + type-tagged events; strict fail-closed decode — see README.md.
const (
	wireMagic    = "GINP"
	envelopeSize = 10
	maxTextUnits = 32

	buttonDown = 1 // Button state byte: pressed
	keyExtFlag = 0x01
	keyUpFlag  = 0x02
)

// wireSeq stamps Marshal envelopes monotonically, wrapping mod 65536.
var wireSeq atomic.Uint32

// Marshal encodes batch as one GINP envelope; seq is stamped process-wide monotonically.
func Marshal(batch []Event) ([]byte, error) {
	if len(batch) == 0 {
		return nil, fmt.Errorf("%w: empty batch", ErrMalformed)
	}
	if len(batch) > MaxBatch {
		return nil, fmt.Errorf("%w: %d events (max %d)", ErrBatchTooLarge, len(batch), MaxBatch)
	}
	size := envelopeSize
	for i := range batch {
		s, err := eventWireSize(&batch[i])
		if err != nil {
			return nil, err
		}
		size += s
	}
	buf := make([]byte, envelopeSize, size)
	buf[0], buf[1], buf[2], buf[3] = wireMagic[0], wireMagic[1], wireMagic[2], wireMagic[3]
	buf[4] = Version
	buf[5] = 0
	binary.LittleEndian.PutUint16(buf[6:8], nextSeq())
	binary.LittleEndian.PutUint16(buf[8:10], uint16(len(batch)))
	for i := range batch {
		buf = appendEvent(buf, &batch[i])
	}
	return buf, nil
}

func nextSeq() uint16 { return uint16(wireSeq.Add(1) & 0xffff) }

// eventWireSize validates one event and returns its wire length.
func eventWireSize(e *Event) (int, error) {
	switch e.Kind {
	case KindMoveAbs, KindMoveRel, KindWheel, KindKey:
		return 5, nil
	case KindButton:
		if e.Button > ButtonMiddle {
			return 0, fmt.Errorf("%w: button %d", ErrMalformed, e.Button)
		}
		return 3, nil
	case KindText:
		if err := validateText(e.Text); err != nil {
			return 0, err
		}
		return 2 + 2*len(e.Text), nil
	default:
		return 0, fmt.Errorf("%w: kind %#x", ErrMalformed, e.Kind)
	}
}

func appendEvent(buf []byte, e *Event) []byte {
	buf = append(buf, byte(e.Kind))
	switch e.Kind {
	case KindMoveAbs:
		buf = binary.LittleEndian.AppendUint16(buf, e.X)
		buf = binary.LittleEndian.AppendUint16(buf, e.Y)
	case KindMoveRel:
		buf = binary.LittleEndian.AppendUint16(buf, uint16(e.DX))
		buf = binary.LittleEndian.AppendUint16(buf, uint16(e.DY))
	case KindButton:
		var state uint8
		if e.Down {
			state = buttonDown
		}
		buf = append(buf, byte(e.Button), state)
	case KindWheel:
		buf = binary.LittleEndian.AppendUint32(buf, uint32(e.Wheel))
	case KindKey:
		var flags uint8
		if e.Extended {
			flags |= keyExtFlag
		}
		if e.Up {
			flags |= keyUpFlag
		}
		buf = append(buf, e.VK)
		buf = binary.LittleEndian.AppendUint16(buf, e.Scan)
		buf = append(buf, flags)
	case KindText:
		buf = append(buf, uint8(len(e.Text)))
		for _, u := range e.Text {
			buf = binary.LittleEndian.AppendUint16(buf, u)
		}
	}
	return buf
}

// Unmarshal decodes one envelope strictly; any violation rejects the whole batch.
func Unmarshal(b []byte) ([]Event, error) {
	if len(b) < envelopeSize {
		if len(b) >= len(wireMagic) && string(b[:len(wireMagic)]) != wireMagic {
			return nil, fmt.Errorf("%w: % x", ErrBadMagic, b[:len(wireMagic)])
		}
		return nil, fmt.Errorf("%w: header %d of %d bytes", ErrMalformed, len(b), envelopeSize)
	}
	if string(b[:len(wireMagic)]) != wireMagic {
		return nil, fmt.Errorf("%w: % x", ErrBadMagic, b[:len(wireMagic)])
	}
	if b[4] != Version {
		return nil, fmt.Errorf("%w: %d (want %d)", ErrBadVersion, b[4], Version)
	}
	if b[5] != 0 {
		return nil, fmt.Errorf("%w: flags %#02x", ErrMalformed, b[5])
	}
	count := binary.LittleEndian.Uint16(b[8:10])
	if count == 0 {
		return nil, fmt.Errorf("%w: count 0", ErrMalformed)
	}
	if count > MaxBatch {
		return nil, fmt.Errorf("%w: count %d (max %d)", ErrBatchTooLarge, count, MaxBatch)
	}
	events := make([]Event, 0, count)
	off := envelopeSize
	for i := 0; i < int(count); i++ {
		e, n, err := decodeEvent(b[off:])
		if err != nil {
			return nil, fmt.Errorf("event %d: %w", i, err)
		}
		events = append(events, e)
		off += n
	}
	if off != len(b) {
		return nil, fmt.Errorf("%w: %d trailing bytes", ErrMalformed, len(b)-off)
	}
	return events, nil
}

// decodeEvent decodes one type-prefixed event; n is the total wire size.
func decodeEvent(b []byte) (Event, int, error) {
	if len(b) == 0 {
		return Event{}, 0, fmt.Errorf("%w: kind byte missing", ErrMalformed)
	}
	kind := Kind(b[0])
	var e Event
	e.Kind = kind
	switch kind {
	case KindMoveAbs:
		if len(b) < 5 {
			return Event{}, 0, fmt.Errorf("%w: kind %#x body %d of 4 bytes", ErrMalformed, b[0], len(b)-1)
		}
		e.X = binary.LittleEndian.Uint16(b[1:3])
		e.Y = binary.LittleEndian.Uint16(b[3:5])
		return e, 5, nil
	case KindMoveRel:
		if len(b) < 5 {
			return Event{}, 0, fmt.Errorf("%w: kind %#x body %d of 4 bytes", ErrMalformed, b[0], len(b)-1)
		}
		e.DX = int16(binary.LittleEndian.Uint16(b[1:3]))
		e.DY = int16(binary.LittleEndian.Uint16(b[3:5]))
		return e, 5, nil
	case KindButton:
		if len(b) < 3 {
			return Event{}, 0, fmt.Errorf("%w: kind %#x body %d of 2 bytes", ErrMalformed, b[0], len(b)-1)
		}
		if b[1] > byte(ButtonMiddle) {
			return Event{}, 0, fmt.Errorf("%w: button %d", ErrMalformed, b[1])
		}
		switch b[2] {
		case 0:
		case buttonDown:
			e.Down = true
		default:
			return Event{}, 0, fmt.Errorf("%w: button state %d", ErrMalformed, b[2])
		}
		e.Button = Button(b[1])
		return e, 3, nil
	case KindWheel:
		if len(b) < 5 {
			return Event{}, 0, fmt.Errorf("%w: kind %#x body %d of 4 bytes", ErrMalformed, b[0], len(b)-1)
		}
		e.Wheel = int32(binary.LittleEndian.Uint32(b[1:5]))
		return e, 5, nil
	case KindKey:
		if len(b) < 5 {
			return Event{}, 0, fmt.Errorf("%w: kind %#x body %d of 4 bytes", ErrMalformed, b[0], len(b)-1)
		}
		if b[4]&^(keyExtFlag|keyUpFlag) != 0 {
			return Event{}, 0, fmt.Errorf("%w: kind %#x unknown key flag bits %#02x", ErrMalformed, b[0], b[4])
		}
		e.VK = b[1]
		e.Scan = binary.LittleEndian.Uint16(b[2:4])
		e.Extended = b[4]&keyExtFlag != 0
		e.Up = b[4]&keyUpFlag != 0
		return e, 5, nil
	case KindText:
		if len(b) < 2 {
			return Event{}, 0, fmt.Errorf("%w: kind %#x length byte missing", ErrMalformed, b[0])
		}
		n := int(b[1])
		if n == 0 || n > maxTextUnits {
			return Event{}, 0, fmt.Errorf("%w: %d units (1..%d)", ErrBadText, n, maxTextUnits)
		}
		total := 2 + 2*n
		if len(b) < total {
			return Event{}, 0, fmt.Errorf("%w: kind %#x text body %d of %d bytes", ErrMalformed, b[0], len(b)-2, 2*n)
		}
		e.Text = make([]uint16, n)
		for j := 0; j < n; j++ {
			e.Text[j] = binary.LittleEndian.Uint16(b[2+2*j:])
		}
		if err := validateText(e.Text); err != nil {
			return Event{}, 0, err
		}
		return e, total, nil
	default:
		return Event{}, 0, fmt.Errorf("%w: unknown kind %#x", ErrMalformed, b[0])
	}
}

// validateText enforces 1..32 UTF-16 units with no lone surrogates.
func validateText(units []uint16) error {
	if len(units) == 0 || len(units) > maxTextUnits {
		return fmt.Errorf("%w: %d units (1..%d)", ErrBadText, len(units), maxTextUnits)
	}
	for i := 0; i < len(units); i++ {
		u := units[i]
		if u >= 0xD800 && u < 0xDC00 { // high surrogate must pair
			if i+1 >= len(units) || units[i+1] < 0xDC00 || units[i+1] > 0xDFFF {
				return fmt.Errorf("%w: unpaired high surrogate at %d", ErrBadText, i)
			}
			i++
			continue
		}
		if u >= 0xDC00 && u <= 0xDFFF {
			return fmt.Errorf("%w: unpaired low surrogate at %d", ErrBadText, i)
		}
	}
	return nil
}
