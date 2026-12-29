package datautils

import (
	"bytes"
	"encoding/binary"
	"log"
	"math"
)

const (
	bitsPerByte   = 8
	bytesPerint16 = 2
	bytesPerint32 = 4
	bytesPerint64 = 8
)

// StreamWriter allows you to create a byte array by streaming in writes of various sizes
type StreamWriter struct {
	data      *bytes.Buffer
	bitOffset int
	bitCache  byte
}

// CreateStreamWriter creates a new StreamWriter instance
func CreateStreamWriter() *StreamWriter {
	result := &StreamWriter{
		data: new(bytes.Buffer),
	}

	return result
}

// Offset returns bit offset
func (v *StreamWriter) Offset() int {
	return v.bitOffset
}

// GetBytes returns the byte slice of the underlying data
func (v *StreamWriter) GetBytes() []byte {
	return v.data.Bytes()
}

// PushBytes writes bytes to the stream
func (v *StreamWriter) PushBytes(b ...byte) {
	v.data.Write(b)
}

// PushBit pushes single bit into stream
// WARNING: if you'll use PushBit, offset'll be less than 8, and if you'll
// use another Push... method, bits'll not be pushed
func (v *StreamWriter) PushBit(b bool) {
	if b {
		v.bitCache |= 1 << v.bitOffset
	}
	v.bitOffset++

	if v.bitOffset != bitsPerByte {
		return
	}

	v.data.WriteByte(v.bitCache)
	v.bitCache = 0
	v.bitOffset = 0
}

// PushBits pushes bits (with max range 8)
func (v *StreamWriter) PushBits(b byte, bits int) {
	if bits > bitsPerByte {
		log.Print("input bits number must be less (or equal) than 8")
	}

	v.pushBits(uint64(b), bits)
}

// PushBits16 pushes bits (with max range 16)
func (v *StreamWriter) PushBits16(b uint16, bits int) {
	if bits > bitsPerByte*bytesPerint16 {
		log.Print("input bits number must be less (or equal) than 16")
	}

	v.pushBits(uint64(b), bits)
}

// PushBits32 pushes bits (with max range 32)
func (v *StreamWriter) PushBits32(b uint32, bits int) {
	if bits > bitsPerByte*bytesPerint32 {
		log.Print("input bits number must be less (or equal) than 32")
	}

	v.pushBits(uint64(b), bits)
}

// PushBits64 pushes bits (with max range 64)
func (v *StreamWriter) PushBits64(b uint64, bits int) {
	if bits > bitsPerByte*bytesPerint64 {
		log.Print("input bits number must be less (or equal) than 32")
	}

	v.pushBits(b, bits)
}

// pushBits writes the low n bits, least significant first.
func (v *StreamWriter) pushBits(val uint64, n int) {
	if n <= 0 {
		return
	}

	// Discard any bits that must not reach the next field.
	val &= 1<<n - 1

	// Finish the partial byte before shifting, so a full 64-bit value fits.
	if v.bitOffset > 0 {
		v.bitCache |= byte(val&math.MaxUint8) << v.bitOffset

		free := bitsPerByte - v.bitOffset
		if n < free {
			v.bitOffset += n

			return
		}

		v.data.WriteByte(v.bitCache)

		val >>= free
		n -= free
	}

	for n >= bitsPerByte {
		v.data.WriteByte(byte(val & math.MaxUint8))

		val >>= bitsPerByte
		n -= bitsPerByte
	}

	v.bitCache = byte(val & math.MaxUint8)
	v.bitOffset = n
}

// PushInt16 writes a int16 word to the stream
func (v *StreamWriter) PushInt16(val int16) {
	v.PushUint16(uint16(val))
}

// PushUint16 writes an uint16 word to the stream
func (v *StreamWriter) PushUint16(val uint16) {
	var b [bytesPerint16]byte

	binary.LittleEndian.PutUint16(b[:], val)
	v.data.Write(b[:])
}

// PushInt32 writes a int32 dword to the stream
func (v *StreamWriter) PushInt32(val int32) {
	v.PushUint32(uint32(val))
}

// PushUint32 writes a uint32 dword to the stream
func (v *StreamWriter) PushUint32(val uint32) {
	var b [bytesPerint32]byte

	binary.LittleEndian.PutUint32(b[:], val)
	v.data.Write(b[:])
}

// PushInt64 writes a uint64 qword to the stream
func (v *StreamWriter) PushInt64(val int64) {
	v.PushUint64(uint64(val))
}

// PushUint64 writes a uint64 qword to the stream
func (v *StreamWriter) PushUint64(val uint64) {
	var b [bytesPerint64]byte

	binary.LittleEndian.PutUint64(b[:], val)
	v.data.Write(b[:])
}

// Align aligns stream writer to bytes
func (v *StreamWriter) Align() {
	if v.bitOffset > 0 {
		v.data.WriteByte(v.bitCache)
		v.bitCache = 0
		v.bitOffset = 0
	}
}
