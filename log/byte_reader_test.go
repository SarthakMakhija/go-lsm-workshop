package log

import (
	"encoding/binary"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestByteReaderUint16AdvancesPosition(t *testing.T) {
	buf := make([]byte, 4)
	binary.LittleEndian.PutUint16(buf[0:], 7)
	binary.LittleEndian.PutUint16(buf[2:], 42)

	reader := newByteReader(buf)
	assert.Equal(t, uint16(7), reader.uint16())
	assert.Equal(t, uint16(42), reader.uint16())
	assert.Equal(t, 0, reader.remaining())
}

func TestByteReaderTakeAdvancesPosition(t *testing.T) {
	reader := newByteReader([]byte("consensusraft"))
	assert.Equal(t, []byte("consensus"), reader.take(9))
	assert.Equal(t, []byte("raft"), reader.take(4))
	assert.Equal(t, 0, reader.remaining())
}

func TestByteReaderRemaining(t *testing.T) {
	reader := newByteReader(make([]byte, 10))
	assert.Equal(t, 10, reader.remaining())
	reader.take(3)
	assert.Equal(t, 7, reader.remaining())
	reader.uint16()
	assert.Equal(t, 5, reader.remaining())
}

func TestByteReaderMatchesWALRecordShape(t *testing.T) {
	buf := make([]byte, 2+len("consensus")+2+len("raft"))
	binary.LittleEndian.PutUint16(buf[0:], uint16(len("consensus")))
	copy(buf[2:], "consensus")
	binary.LittleEndian.PutUint16(buf[2+len("consensus"):], uint16(len("raft")))
	copy(buf[2+len("consensus")+2:], "raft")

	reader := newByteReader(buf)
	keySize := reader.uint16()
	key := reader.take(int(keySize))
	valueSize := reader.uint16()
	value := reader.take(int(valueSize))

	assert.Equal(t, []byte("consensus"), key)
	assert.Equal(t, []byte("raft"), value)
	assert.Equal(t, 0, reader.remaining())
}
