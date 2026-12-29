package datareader

import (
	"bytes"
	"errors"
	"io"
	"testing"
)

// Check the word-sized path against single-bit reads at every offset,
// including fields crossing a 64-bit boundary or the end of the input.
func TestBitFields(t *testing.T) {
	data := []byte{0xfe, 0x03, 0x05, 0x11, 0x49, 0x75, 0x8f, 0xfa, 0x19, 0xe3}
	for start := 0; start <= len(data)*byteLen+1; start++ {
		for width := 0; width <= int64Len; width++ {
			r, ref := NewReader(data), NewReader(data)
			r.SkipBits(uint64(start))
			ref.SkipBits(uint64(start))

			var want uint64

			for shift := range width {
				if ref.GetBit() {
					want |= 1 << shift
				}
			}

			got := r.GetBits64(width)
			if got != want || !errors.Is(r.Error(), ref.Error()) || r.bitPosition != ref.bitPosition {
				t.Fatalf("start %d, width %d: got (%x, %v, %d), want (%x, %v, %d)",
					start, width, got, r.Error(), r.bitPosition, want, ref.Error(), ref.bitPosition)
			}
		}
	}
}

func TestBulkReads(t *testing.T) {
	data := []byte{0xf7, 0x2a, 0x91, 0x5b, 0x0e, 0xcc, 0x5a, 0xbf, 0x83, 0x19}
	for start := 0; start <= len(data)*byteLen+1; start++ {
		for count := 0; count <= len(data)+1; count++ {
			r, ref := NewReader(data), NewReader(data)
			r.SkipBits(uint64(start))
			ref.SkipBits(uint64(start))

			want := make([]byte, count)
			for i := range want {
				want[i] = ref.GetByte()
			}

			got := r.GetBytes(count)
			if got == nil || !bytes.Equal(got, want) || !errors.Is(r.Error(), ref.Error()) || r.bitPosition != ref.bitPosition {
				t.Fatalf("GetBytes at bit %d, count %d: got (%x, %v, %d), want (%x, %v, %d)",
					start, count, got, r.Error(), r.bitPosition, want, ref.Error(), ref.bitPosition)
			}

			r = NewReader(data)
			r.SkipBits(uint64(start))

			buf := bytes.Repeat([]byte{0xff}, count)
			n, err := r.Read(buf)

			full := min(count, (len(data)*byteLen-start)/byteLen)
			if n != full || !errors.Is(err, ref.Error()) || !bytes.Equal(buf[:n], want[:full]) {
				t.Fatalf("Read at bit %d, count %d: got (%x, %v, %d), want (%x, %v, %d)",
					start, count, buf[:n], err, n, want[:full], ref.Error(), full)
			}

			if errors.Is(err, io.EOF) && (buf[n] != 0xff || r.bitPosition != uint64(start+(full+1)*byteLen)) {
				t.Fatalf("Read at bit %d, count %d: unexpected write or position after EOF", start, count)
			}
		}
	}
}

func TestReadOverlappingBuffer(t *testing.T) {
	data := []byte{1, 2, 3, 4, 5, 6, 7, 8, 9, 10}
	dst := data[1:]

	n, err := NewReader(data).Read(dst)
	if err != nil || n != len(dst) || !bytes.Equal(dst, bytes.Repeat([]byte{1}, len(dst))) {
		t.Fatalf("overlapping Read returned (%x, %d, %v), expected each write to affect the next read", dst, n, err)
	}
}

func TestGetBytesOwnsResult(t *testing.T) {
	data := []byte{0x12, 0x34}
	got := NewReader(data).GetBytes(len(data))
	got[0] = 0

	if data[0] != 0x12 {
		t.Fatal("changing GetBytes result changed the input")
	}
}
