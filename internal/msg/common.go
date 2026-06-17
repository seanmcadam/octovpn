package msg

import (
	"octovpn/internal/interfaces"
	"sync"
)

var MsgCounter = struct {
	mu sync.Mutex
	ID interfaces.MsgIDType
}{
	mu: sync.Mutex{},
	ID: 0,
}

func GetNextMsgID() interfaces.MsgIDType {
	MsgCounter.mu.Lock()
	defer MsgCounter.mu.Unlock()

	MsgCounter.ID++
	return MsgCounter.ID
}
