#### Memtable Assignments

1. Assignment 1 (memtable.go)

```go
    memtable.entries.Put(key, value)
```

2. Assignment 2 (memtable.go)

```go
    memtable.entries.Put(key, value)
```

3. Assignment 3 (memtable.go)

```go
    value, ok := memtable.entries.Get(key)
    if !ok || value.IsEmpty() {
        return kv.EmptyValue, false
    }
    return value, true
```

#### Arena + SortedLinkedList Assignments

1. Assignment 1 (arena.go)

```go
    possibleNextOffset := arena.nextOffset.Load()
    if arena.nextOffset.CompareAndSwap(possibleNextOffset, possibleNextOffset+size) {
        return possibleNextOffset, nil
    }
```

2. Assignment 2 (node.go)

```go
    nodeSize := nodeHeaderSize + uint32(keyLength) + uint32(valueLength)
``

3. Assignment 3 (node.go)

```go
    binary.LittleEndian.PutUint16(arena.buffer[offset+keyLengthOffset:], keyLength)
    binary.LittleEndian.PutUint16(arena.buffer[offset+valueLengthOffset:], valueLength)
```

4. Assignment 4 (node.go)

```go
    copy(arena.buffer[keyStart:keyEnd], encodedKey)
    copy(arena.buffer[keyEnd:valueEnd], valBytes)
```

5. Assignment 5 (node.go)

```go
    ptr := (*uint32)(unsafe.Pointer(&node.arena.buffer[node.offset+nextOffsetOffset]))
	atomic.StoreUint32(ptr, next.offset)
```

#### WAL Assignments

1. Assignment 1

```go
	binary.LittleEndian.PutUint16(buffer, uint16(key.EncodedSizeInBytes()))
	copy(buffer[block.ReservedKeySize:], key.EncodedBytes())

	binary.LittleEndian.PutUint16(buffer[block.ReservedKeySize+key.EncodedSizeInBytes():], uint16(value.SizeInBytes()))
	copy(buffer[block.ReservedKeySize+key.EncodedSizeInBytes()+block.ReservedValueSize:], value.Bytes())

    _, err := wal.file.Write(buffer)
```

2. Assignment 2

```go
    keySize := binary.LittleEndian.Uint16(bytes)
    key := bytes[block.ReservedKeySize : uint16(block.ReservedKeySize)+keySize]

    valueSize := binary.LittleEndian.Uint16(bytes[uint16(block.ReservedKeySize)+keySize:])
    value := bytes[uint16(block.ReservedKeySize)+keySize+uint16(block.ReservedValueSize) : uint16(block.ReservedKeySize)+keySize+uint16(block.ReservedValueSize)+valueSize]
```

#### SSTableBuilder Assignments

1. Assignment 1 (table/builder.go)

```go
    if builder.blockBuilder.Add(key, value) {
		return
	}
```

2. Assignment 2 (table/builder.go)

```go
    encodedBlock := builder.blockBuilder.Build().Encode()
	builder.blockMetaList.Add(block.Meta{
		BlockStartingOffset: uint32(len(builder.allBlocksData)),
		StartingKey:         builder.startingKey,
		EndingKey:           builder.endingKey,
	})
	builder.allBlocksData = append(builder.allBlocksData, encodedBlock...)
```

3. Assignment 3 (table/builder.go)

```go
    buffer.Write(builder.allBlocksData)          //data blocks
	buffer.Write(builder.blockMetaList.Encode()) //metadata section block.MetaList.Encode()
	buffer.Write(blockMetaStartingOffset())      //4 bytes to indicate where the meta section starts from
	
    buffer.Write(encodedFilter)             //bloom filter section bloom.Filter.Encode()
	buffer.Write(bloomFilterStartingOffset) //4 bytes to indicate where the bloom filter section starts from
```

#### BlockBuilder Assignments

1. Assignment 1 (block/builder.go)

```go
    binary.LittleEndian.PutUint16(keyValueBuffer[:], uint16(key.EncodedSizeInBytes()))
	copy(keyValueBuffer[ReservedKeySize:], key.EncodedBytes())

	binary.LittleEndian.PutUint16(keyValueBuffer[ReservedKeySize+key.EncodedSizeInBytes():], uint16(value.SizeInBytes()))
	copy(keyValueBuffer[ReservedKeySize+key.EncodedSizeInBytes()+ReservedValueSize:], value.Bytes())
```

#### Bloom filter Assignments

1. Assignment 1 (filter.go)

```go
for index := 0; index < len(positions); index++ {
    position := positions[index]
    filter.bitVector.Set(uint(position))
}
```

2. Assignment 2 (filter.go)

```go
for index := 0; index < len(positions); index++ {
    position := positions[index]
    if !filter.bitVector.Test(uint(position)) {
        return false
    }
}
```

#### SSTable Assignments

1. Assignment 1 (table.go)

```go
    table.file.Read(int64(startingOffset), buffer)
```

2. Assignment 2 (filter.go)

```go
    table.blockMetaList.MaybeBlockMetaContaining(key)
```

3. Assignment 3  (meta.go)

```go
    mid := low + (high-low)/2
    meta := metaList.list[mid]
    switch key.CompareKeysWithDescendingTimestamp(meta.StartingKey) {
    case -1:
        high = mid - 1
    case 0:
        return meta, mid
    case 1:
        possibleIndex = mid
        low = mid + 1
    }
```

#### Transactions Assignments

1. Assignment 1 (txn/transaction.go)

```go
    beginTimestamp := oracle.nextTimestamp - 1
```

2. Assignment 2 (txn/oracle.go)

```go
    commitTimestamp := oracle.nextTimestamp
```

3. Assignment 3 (txn/oracle.go)

```go
    for _, committedTransaction := range oracle.readyToCommitTransactions {
		if committedTransaction.commitTimestamp <= transaction.beginTimestamp {
			continue
		}
		for _, key := range transaction.reads {
			if committedTransaction.transaction.batch.Contains(key) {
				return true
			}
		}
	}
```

4. Assignment 4: (txn/transaction.go)

```go
    transaction.trackReads(key)
```

5. Assignment 5: (txn/transaction.go)

```go
    transaction.oracle.executor.submit(kv.NewTimestampedBatchFrom(*transaction.batch, commitTimestamp)
```

6. Assignment 6: (txn/executor.go)

```go
    executor.state.Set(executionRequest.batch)
    executionRequest.future.MarkDoneAsError(err)
    executionRequest.future.MarkDoneAsOk()
```

#### Compaction

1. Assignment 1: (compact/simple_leveled.go)

```go
    (float64(ssTableCountByLevel[lowerLevel]) / float64(ssTableCountByLevel[level])) * 100
```

2. Assignment 2: (compact/compaction.go)

```go
    compaction.ssTablesFromIterator(iterator.NewMergeIterator(iterators, iterator.NoOperationOnCloseCallback))
```

3. Assignment 3: (compact/compaction.go)

```go
    if sameAsLastRawKey && !firstKeyOccurrence {
        if err := iterator.Next(); err != nil {
            return nil, err
        }
        continue
    }
```