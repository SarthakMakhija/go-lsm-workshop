package internal

import (
	"go-lsm-workshop/kv"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestNodeFieldAccessors(t *testing.T) {
	arena := NewArena(1024)
	key := kv.NewKey([]byte("consensus"), 10)
	value := kv.NewValue([]byte("raft"))

	node, err := newNode(arena, key, value)
	assert.Nil(t, err)

	assert.Equal(t, uint16(len(key.EncodedBytes())), node.keyLength())
	assert.Equal(t, uint16(len(value.Bytes())), node.valueLength())
	assert.Equal(t, key.EncodedBytes(), node.keyBytes())
	assert.Equal(t, value.Bytes(), node.valueBytes())
}

func TestNodeFieldAccessorsWithEmptyValue(t *testing.T) {
	arena := NewArena(1024)
	key := kv.NewKey([]byte("consensus"), 10)
	value := kv.NewValue(nil)

	node, err := newNode(arena, key, value)
	assert.Nil(t, err)

	assert.Equal(t, uint16(0), node.valueLength())
	assert.Empty(t, node.valueBytes())
}
