package main

import (
	"encoding/binary"

	"github.com/google/uuid"
)

type CompleteMessage struct {
	RootId      uuid.UUID
	CompletedId uuid.UUID
	Children    []uuid.UUID
}

func Begin(rootId uuid.UUID, msgId uuid.UUID, nodeId uint16, topologyId uint16) []byte {
	msg := make([]byte, 37)
	msg[0] = 7
	binary.BigEndian.PutUint16(msg[3:], nodeId)
	binary.BigEndian.PutUint16(msg[1:], topologyId)

	copy(msg[5:21], rootId[:])
	copy(msg[21:], msgId[:])
	return msg
}

func Complete(completeMsg CompleteMessage) []byte {
	length := 35 + len(completeMsg.Children)*16
	count := len(completeMsg.Children)
	msg := make([]byte, length)
	msg[0] = 8
	copy(msg[1:17], completeMsg.RootId[:])
	copy(msg[17:], completeMsg.CompletedId[:])
	msg[33] = byte(count >> 8)
	msg[34] = byte(count)
	for i, u := range completeMsg.Children {
		since := 35 + i*16
		copy(msg[since:], u[:])
	}
	return msg
}
