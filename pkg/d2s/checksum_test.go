package d2s

import (
	"bytes"
	"encoding/binary"
	"testing"
)

func TestCalculateChecksum(t *testing.T) {
	// Includes a non-zero checksum field and enough data to wrap repeatedly.
	for _, size := range []int{16, 31, 32, 33, 958, 8193} {
		buf := make([]byte, size)
		for n := range buf {
			buf[n] = byte((n*137 + 255) & 0xff)
		}

		want := bytes.Clone(buf)

		var sum uint32

		for _, b := range want {
			sum = ((sum << 1) | (sum >> 31)) + uint32(b)
		}

		binary.LittleEndian.PutUint32(want[12:16], sum)
		CalculateChecksum(&buf)

		if !bytes.Equal(buf, want) {
			t.Fatalf("size %d: unexpected checksum or changed other data", size)
		}
	}
}
