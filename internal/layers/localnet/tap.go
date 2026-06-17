package localnet

import (
	"fmt"
	"io"
	"log"
	"octovpn/internal/interfaces"
	"octovpn/internal/layers"
	"octovpn/internal/lib/safebuffer"
	"octovpn/internal/pingtracker"
	"time"
)

const (
	TAPSETIFF = 0x400454ca // Linux ioctl for TAPSETIFF
)

type Tap struct {
	layer     layers.LayerStruct
	recvbuf   *safebuffer.SafeByteBuffer
	tapDevice io.ReadWriteCloser
}

func NewTap(config *TapConfig, msgFn func() chan<- interfaces.MsgInterface) interfaces.LayerInterface {

	l := &Tap{
		layer:   layers.NewLayer(msgFn, interfaces.LayerLevelTap),
		recvbuf: safebuffer.NewSafeByteBuffer(),
	}
	td, err := OpenTapDevice(config.Name, config.Ip, config.Mask)
	if err != nil {
		log.Fatalf("Failed to open tap device: %v", err)
	}
	l.tapDevice = td

	go l.goRead()

	l.layer.Register(interfaces.PACKET_ETH, l.Drop, l.Send)
	l.layer.Register(interfaces.PACKET_IP4, l.Drop, l.Send)
	l.layer.Register(interfaces.PACKET_IP6, l.Drop, l.Send)
	l.layer.Register(interfaces.PACKET_IP, l.Drop, l.Send)
	l.layer.Register(interfaces.UNHANDLED, l.Drop, l.Drop)
	return l
}

func (z *Tap) Done() <-chan struct{} {
	return z.layer.Ctx().Done()
}

func (z *Tap) IsUp() bool {
	return z.layer.Up
}

func (z *Tap) Close() {
	z.tapDevice.Close()
	z.layer.Close()
}

func (z *Tap) GetLayerID() interfaces.LayerIDType {
	return z.layer.GetLayerID()
}

func (z *Tap) GetLayerLevel() interfaces.LayerLevelType {
	return z.layer.GetLayerLevel()
}

func (z *Tap) Msg(m interfaces.MsgInterface) error {
	err := z.layer.Msg(m)
	if err == interfaces.LayerClosedErr {
		z.layer.Log("Tap: Layer Closed")
		z.Close()
	}
	return err
}

func (z *Tap) SendToChild(m interfaces.MsgInterface) error {
	// HERE
	return nil
}

func (z *Tap) Send(m interfaces.MsgInterface) error {
	if m == nil {
		log.Println("Transport: received nil message, ignoring")
		return nil
	}

	if m.Direction() == interfaces.MsgDirectionUp {
		return z.layer.SendToParent(m)
	}
	return z.SendToChild(m)
}

func (z *Tap) Drop(m interfaces.MsgInterface) error {
	z.layer.Log(fmt.Sprintf("Drop Msg: %s", m.MsgDebug()))
	return fmt.Errorf("Drop Msg: %s", m.MsgDebug())
}

func (z *Tap) Connection(m interfaces.MsgInterface) error {
	return z.layer.ConnectionHandler(m)
}

func (z *Tap) GetLatency(...pingtracker.TrackerDuration) (time.Duration, error) {
	return 0, nil
}

func (z *Tap) GetLossPct(...pingtracker.TrackerDuration) (uint8, error) {
	return 0, nil
}

func (z *Tap) SetUp() error {
	return nil
}

func (z *Tap) SetDn() error {
	return nil
}

func (z *Tap) SetLatency(l time.Duration) error {
	panic("Tap: SetLatency is not implemented for Tap")
}

func (z *Tap) SetLossPct(l uint8) error {
	panic("Tap: SetLossPct is not implemented for Tap")
}

func (z *Tap) goRead() {
	for {
		select {
		case <-z.layer.Ctx().Done():
			return
		default:
		}

		buf := make([]byte, 1580)
		n, err := z.tapDevice.Read(buf)
		if err != nil {
			z.layer.Log(fmt.Sprintf("Tap: Read error: %v", err))
			return
		}

		m, err := z.recvbuf.Write(buf[:n])
		if err != nil {
			z.layer.Log(fmt.Sprintf("Tap: Write error: %v", err))
			return
		}
		if m != n {
			z.layer.Log(fmt.Sprintf("Tap: Write length mismatch: expected %d, got %d", n, m))
			return
		}
	}
}
