package layers

import (
	"fmt"
	"octovpn/internal/interfaces"
)

type MsgMatrixMap map[interfaces.MsgNameType]*msgMatrixEntry

type msgMatrixEntry struct {
	DirectionUp   func(interfaces.MsgInterface) error
	DirectionDown func(interfaces.MsgInterface) error
}

func (mm MsgMatrixMap) ProcessMsg(m interfaces.MsgInterface) error {
	name := m.MsgName()
	dir := m.Direction()

	// fmt.Printf("MsgMatrix: %s Dir %s\n", m.MsgDebug(), dir.String())

	if f, ok := mm[name]; ok {
		if dir == interfaces.MsgDirectionUp {
			if f.DirectionUp != nil {
				return f.DirectionUp(m)
			}
		} else {
			if f.DirectionDown != nil {
				return f.DirectionDown(m)
			}
		}
	}

	if f, ok := mm[interfaces.UNHANDLED]; ok {
		if dir == interfaces.MsgDirectionUp {
			if f.DirectionUp != nil {
				return f.DirectionUp(m)
			}
		} else {
			if f.DirectionDown != nil {
				return f.DirectionDown(m)
			}
		}
	}

	return fmt.Errorf("MsgMatrix: No handler: %s", m.MsgDebug())
}

func (m MsgMatrixMap) RegisterUp(msgName interfaces.MsgNameType, up func(interfaces.MsgInterface) error) error {
	return m.Register(msgName, up, nil)
}

func (m MsgMatrixMap) RegisterDn(msgName interfaces.MsgNameType, down func(interfaces.MsgInterface) error) error {
	return m.Register(msgName, nil, down)
}
func (m MsgMatrixMap) Register(msgName interfaces.MsgNameType, up func(interfaces.MsgInterface) error, down func(interfaces.MsgInterface) error) error {
	if up == nil && down == nil {
		return fmt.Errorf("MsgMatrix: No handler for up or down %s", msgName)
	}

	if _, ok := m[msgName]; !ok {
		m[msgName] = &msgMatrixEntry {
			DirectionUp:   up,
			DirectionDown: down,
		}
		return nil
	}

	if up != nil {
		m[msgName].DirectionUp = up
	}

	if down != nil {
		m[msgName].DirectionDown = down
	}

	return nil
}
