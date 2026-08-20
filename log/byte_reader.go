package log

import "encoding/binary"

// byteReader sequentially decodes values from a fixed buffer, tracking its
// own read position. Using an int position (rather than repeatedly slicing
// with uint16 arithmetic) avoids overflow once cumulative offsets exceed 64KB.
type byteReader struct {
	buf []byte
	pos int
}

func newByteReader(buf []byte) *byteReader {
	return &byteReader{buf: buf}
}

// uint16 reads the next 2 bytes as a little-endian uint16 and advances the position.
func (reader *byteReader) uint16() uint16 {
	value := binary.LittleEndian.Uint16(reader.buf[reader.pos:])
	reader.pos += 2
	return value
}

// take returns the next n bytes and advances the position.
func (reader *byteReader) take(n int) []byte {
	taken := reader.buf[reader.pos : reader.pos+n]
	reader.pos += n
	return taken
}

// remaining returns the number of unread bytes left in the buffer.
func (reader *byteReader) remaining() int {
	return len(reader.buf) - reader.pos
}
