package log

import (
	"encoding/binary"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestByteWriterUint16AdvancesPosition(t *testing.T) {
	writer := newByteWriter(make([]byte, 4))
	writer.uint16(7)
	writer.uint16(42)

	assert.Equal(t, uint16(7), binary.LittleEndian.Uint16(writer.buf[0:]))
	assert.Equal(t, uint16(42), binary.LittleEndian.Uint16(writer.buf[2:]))
}

func TestByteWriterBytesAdvancesPosition(t *testing.T) {
	writer := newByteWriter(make([]byte, 13))
	writer.bytes([]byte("consensus"))
	writer.bytes([]byte("raft"))

	assert.Equal(t, []byte("consensusraft"), writer.buf)
}

func TestByteWriterMatchesWALRecordShape(t *testing.T) {
	key := []byte("consensus")
	value := []byte("raft")
	buf := make([]byte, 2+len(key)+2+len(value))

	writer := newByteWriter(buf)
	writer.uint16(uint16(len(key)))
	writer.bytes(key)
	writer.uint16(uint16(len(value)))
	writer.bytes(value)

	reader := newByteReader(buf)
	keySize := reader.uint16()
	assert.Equal(t, key, reader.take(int(keySize)))
	valueSize := reader.uint16()
	assert.Equal(t, value, reader.take(int(valueSize)))
}
