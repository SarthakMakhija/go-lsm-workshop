package internal

import (
	"encoding/binary"
	"go-lsm-workshop/kv"
	"sync/atomic"
	"unsafe"
)

/**
 * Binary Layout of a Node at 'nodeOffset' in Arena:
 *
 *  0             2             4                   8                8 + KeyLen         Total Size
 * +-------------+-------------+-------------------+-----------------+------------------+
 * | Key Length  | Val Length  | Next Node Offset  | Key Payload     | Value Payload    |
 * | (uint16)    | (uint16)    | (uint32)          | (KeyLen bytes)  | (ValLen bytes)   |
 * | [ 2 Bytes ] | [ 2 Bytes ] | [ 4 Bytes ]       |                 |                  |
 * +-------------+-------------+-------------------+-----------------+------------------+
 * |<-------- Fixed Header (8 Bytes) ------------->|
 */

// Node represents a handle to a record stored at 'offset' inside an Arena.
type Node struct {
	offset uint32
	arena  *Arena
}

// newNode allocates space in the arena and serializes the header, key, and value.
func newNode(arena *Arena, key kv.Key, value kv.Value) (Node, error) {
	encodedKey := key.EncodedBytes()
	valueBytes := value.Bytes()

	//Assignment 2
	//Step 1: Identify the total nodeSize.
	//Hint, Each node is a composition of Key & Value.
	//Key and Value are variable length data types, so you should be able to encode them in such a way,
	//that you are able to decode the actual key.
	keyLength := uint16(len(encodedKey))
	valueLength := uint16(len(valueBytes))
	nodeSize := nodeHeaderSize + uint32(keyLength) + uint32(valueLength)

	//Question: Are you really allocating or just asking for the node offset?
	offset, err := arena.allocate(nodeSize)
	if err != nil {
		return Node{offset: nullOffset, arena: arena}, err
	}

	// Serialize fixed header fields

	// Assignment 3
	// Step 1: Encode the key length in the byte array.
	// Step 2: Encode the value length in the byte array.
	// Hint, look at the Binary Layout of a Node in the same file.
	binary.LittleEndian.PutUint16(arena.buffer[offset+keyLengthOffset:], keyLength)
	binary.LittleEndian.PutUint16(arena.buffer[offset+valueLengthOffset:], valueLength)
	binary.LittleEndian.PutUint32(arena.buffer[offset+nextOffsetOffset:], nullOffset)

	// Serialize variable payload fields (Key bytes followed by Value bytes)
	keyStart := offset + nodeHeaderSize
	keyEnd := keyStart + uint32(keyLength)
	valueEnd := keyEnd + uint32(valueLength)

	// Assignment 4
	//Step 1: Copy the actual key.
	//Step 2: Copy the actual value.
	copy(arena.buffer[keyStart:keyEnd], encodedKey)
	copy(arena.buffer[keyEnd:valueEnd], valueBytes)

	return Node{offset: offset, arena: arena}, nil
}

// nodeAt creates a Node handle referencing an existing offset in the arena.
func nodeAt(arena *Arena, offset uint32) Node {
	return Node{offset: offset, arena: arena}
}

// IsNull returns true if the node represents a null/nil pointer.
func (node Node) IsNull() bool {
	return node.offset == nullOffset
}

// keyLength returns the length of the key payload stored in this node's header.
func (node Node) keyLength() uint16 {
	return binary.LittleEndian.Uint16(node.arena.buffer[node.offset+keyLengthOffset:])
}

// valueLength returns the length of the value payload stored in this node's header.
func (node Node) valueLength() uint16 {
	return binary.LittleEndian.Uint16(node.arena.buffer[node.offset+valueLengthOffset:])
}

// keyBytes returns the raw key payload bytes.
func (node Node) keyBytes() []byte {
	return node.arena.bytes(node.offset+nodeHeaderSize, uint32(node.keyLength()))
}

// valueBytes returns the raw value payload bytes.
func (node Node) valueBytes() []byte {
	valueStart := node.offset + nodeHeaderSize + uint32(node.keyLength())
	return node.arena.bytes(valueStart, uint32(node.valueLength()))
}

// Key decodes and returns the versioned kv.Key from the node.
func (node Node) Key() kv.Key {
	if node.IsNull() {
		return kv.EmptyKey
	}
	keyLength := binary.LittleEndian.Uint16(node.arena.buffer[node.offset+keyLengthOffset:])
	keyBytes := node.arena.bytes(node.offset+nodeHeaderSize, uint32(keyLength))
	return kv.DecodeFrom(keyBytes)
}

// Value extracts and returns the kv.Value from the node.
func (node Node) Value() kv.Value {
	if node.IsNull() {
		return kv.EmptyValue
	}
	keyLen := uint32(binary.LittleEndian.Uint16(node.arena.buffer[node.offset+keyLengthOffset:]))
	valueLength := uint32(binary.LittleEndian.Uint16(node.arena.buffer[node.offset+valueLengthOffset:]))
	valueStart := node.offset + nodeHeaderSize + keyLen
	valueBytes := node.arena.bytes(valueStart, valueLength)
	return kv.NewValue(valueBytes)
}

// Next returns the handle of the next connected Node in the linked list.
func (node Node) Next() Node {
	if node.IsNull() {
		return Node{offset: nullOffset, arena: node.arena}
	}
	nextOffset := binary.LittleEndian.Uint32(node.arena.buffer[node.offset+nextOffsetOffset : node.offset+nextOffsetOffset+nextOffsetSize])
	return nodeAt(node.arena, nextOffset)
}

// SetNext atomically updates the next pointer offset stored in this node's header.
func (node Node) SetNext(next Node) {
	if !node.IsNull() {
		ptr := (*uint32)(unsafe.Pointer(&node.arena.buffer[node.offset+nextOffsetOffset]))
		atomic.StoreUint32(ptr, next.offset)

		//Assignment 5
		//Step 1: Atomically update the next-offset of the node (node is the receiver)
		//Hint, you can use atomic.StoreUint32(ptr, next.offset)
		//Hint, To use previous hint, all you need to do is get a pointer to the offset
		//where the nodes' offset is stored.
		//Hint, look at the Binary Layout of a Node.
		//Learning: The only atomic operation is Loading and Storing the offset .. !!!!
	}
}
