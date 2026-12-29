package datautils

import (
	"bytes"
	"math"
	"testing"
)

// Compare packed writes with the bit-by-bit definition for every alignment.
func TestPushBits(t *testing.T) {
	for offset := 0; offset < 8; offset++ {
		for _, val := range []uint64{0, 0xffffffffffffffff, 0x925a7634bcf0de81} {
			for width := -1; width <= 64; width++ {
				checkPushBits(t, offset, width, val)
			}
		}
	}
}

func checkPushBits(t *testing.T, offset, width int, val uint64) {
	t.Helper()

	got, want := CreateStreamWriter(), CreateStreamWriter()
	for i := 0; i < offset; i++ {
		got.PushBit(i%2 == 0)
		want.PushBit(i%2 == 0)
	}

	switch {
	case width <= 8:
		got.PushBits(byte(val&math.MaxUint8), width)
	case width <= 16:
		got.PushBits16(uint16(val&math.MaxUint16), width)
	case width <= 32:
		got.PushBits32(uint32(val&math.MaxUint32), width)
	default:
		got.PushBits64(val, width)
	}

	for i := 0; i < width; i++ {
		want.PushBit(val>>i&1 != 0)
	}

	if got.Offset() != want.Offset() || !bytes.Equal(got.GetBytes(), want.GetBytes()) {
		t.Fatalf("offset %d, width %d, value %x: got %x/%d, want %x/%d",
			offset, width, val, got.GetBytes(), got.Offset(), want.GetBytes(), want.Offset())
	}

	got.PushBits(0x2a, 6)
	got.Align()

	for i := 0; i < 6; i++ {
		want.PushBit(i%2 == 1)
	}

	for want.Offset() != 0 {
		want.PushBit(false)
	}

	if got.Offset() != 0 || !bytes.Equal(got.GetBytes(), want.GetBytes()) {
		t.Fatalf("offset %d, width %d, value %x: got %x, want %x", offset, width, val, got.GetBytes(), want.GetBytes())
	}
}

func TestStreamWriterMixed(t *testing.T) {
	sw := CreateStreamWriter()
	sw.PushBits(0xff, 3)
	sw.PushBytes(0xcc, 0xdd)
	sw.PushInt16(-2)
	sw.PushInt32(-3)
	sw.PushInt64(-4)
	sw.PushBits(2, 2)
	sw.Align()
	sw.Align()

	want := []byte{0xcc, 0xdd, 0xfe, 0xff, 0xfd, 0xff, 0xff, 0xff, 0xfc, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0x17}

	if !bytes.Equal(sw.GetBytes(), want) {
		t.Fatalf("got %x, want %x", sw.GetBytes(), want)
	}
}

func TestStreamWriterOverwidth(t *testing.T) {
	sw := CreateStreamWriter()
	sw.PushBits(0xff, 16)
	sw.PushBits16(0xffff, 24)
	sw.PushBits32(0xffffffff, 40)
	sw.PushBits64(0xffffffffffffffff, 72)

	want := []byte{0xff, 0, 0xff, 0xff, 0, 0xff, 0xff, 0xff, 0xff, 0, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0}

	if !bytes.Equal(sw.GetBytes(), want) {
		t.Fatalf("got %x, want %x", sw.GetBytes(), want)
	}
}
