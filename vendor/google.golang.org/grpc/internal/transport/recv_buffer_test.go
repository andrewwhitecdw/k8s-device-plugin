package transport

import (
	"errors"
	"testing"
)

func (s) TestRecvBufferPutNilBufferAfterError(t *testing.T) {
	var b recvBuffer
	b.init()

	// Record an error; subsequent messages are dropped.
	b.put(recvMsg{err: errors.New("boom")})

	// Dropping a recvMsg whose buffer is nil must not panic.
	b.put(recvMsg{err: errors.New("boom")})
	b.put(recvMsg{})
