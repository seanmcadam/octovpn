package layers

import (
	"context"
	"fmt"
	"log"
	"octovpn/internal/interfaces"
)

// type LayerIDType uint32
// type LayerLevelType uint8

// -
// NewLayer( Parent chan msg.Msg, other data )
//
// -
// type LayerInterface interface {
// 	Msg(msg.Msg) error             // Feeds a message to the layer input MsgChan
// 	GetLayerLevel() LayerLevelType // What Am I
// 	GetLayerID() LayerIDType       // Who am I (unique instance)
// 	Close()                        // Cancels the layer's context
// 	IsUp() bool                    // Returns true if the layer is up
// 	Done() <-chan struct{}           // Returns the done channel for the layer
// }

//const (
//	LayerLevelNone interfaces.LayerLevelType = iota
//	LayerLevelPinger
//	LayerLevelTracker
//	LayerLevelTcpClient
//	LayerLevelTcpListen
//	LayerLevelUdpClient
//	LayerLevelUdpListen
//	LayerLevelGreClient
//	LayerLevelGreListen
//	LayerLevelConnMgr
//	LayerLevelTransport
//	LayerLevelSite
//	LayerLevelRouter
//	LayerLevelTun
//	LayerLevelTap
//	LayerLevelSink
//	LayerLevelTest
//	LayerLevelMax
//)

//var LayerClosedErr error = fmt.Errorf("Layer Closed")
const DefaultChanSize = 5


type LayerStruct struct {
	ctx          context.Context
	cancel       context.CancelFunc
	Up           bool
	parentChanFn func() chan<- interfaces.MsgInterface
	msgChan      chan interfaces.MsgInterface
	layerID      interfaces.LayerIDType
	layerLevel   interfaces.LayerLevelType
	mm           MsgMatrixMap
}

func (z *LayerStruct) Ctx() context.Context {
	return z.ctx
}


func NewLayer(msgFn func() chan<- interfaces.MsgInterface, level interfaces.LayerLevelType) LayerStruct {
	ctx, cancel := context.WithCancel(context.Background())
	l := LayerStruct{
		ctx:          ctx,
		cancel:       cancel,
		Up:           false,
		parentChanFn: msgFn,
		msgChan:      make(chan interfaces.MsgInterface, DefaultChanSize),
		layerLevel:   level,
		layerID:      GetNextLayerID(),
		mm:           MsgMatrixMap{},
	}

	go l.GoRun()

	return l
}

func (z LayerStruct) RegisterUp(msgName interfaces.MsgNameType, up func(interfaces.MsgInterface) error) error {
	return z.mm.RegisterUp(msgName, up)
}

func (z LayerStruct) RegisterDn(msgName interfaces.MsgNameType, down func(interfaces.MsgInterface) error) error {
	return z.mm.RegisterDn(msgName, down)
}

func (z LayerStruct) Register(msgName interfaces.MsgNameType, up func(interfaces.MsgInterface) error, down func(interfaces.MsgInterface) error) error {
	return z.mm.Register(msgName, up, down)
}

func (z *LayerStruct) Msg(m interfaces.MsgInterface) error {
	for {
		select {
		case <-z.ctx.Done():
			return interfaces.LayerClosedErr
		case z.msgChan <- m:
			return nil
		}
	}
}

func (z *LayerStruct) GetMsgChan() (MsgChan chan<- interfaces.MsgInterface) {
	if z.msgChan == nil {
		panic("GetMsgChan: MsgChan is nil")
	}
	return z.msgChan
}

func (z *LayerStruct) GetLayerLevel() interfaces.LayerLevelType {
	return z.layerLevel
}

func (z *LayerStruct) GetLayerID() interfaces.LayerIDType {
	return z.layerID
}

func (z *LayerStruct) Close() {
	z.Up = false
	z.cancel()
}

func (c *LayerStruct) SendToParent(m interfaces.MsgInterface) error {
	c.Log(fmt.Sprintf("SendToParent %s", m.MsgDebug()))

	select {
	case <-c.ctx.Done():
		fmt.Printf("SendToParent Layer %d: Context closed, not sending %T to parent\n", c.GetLayerID(), m)
		return nil
	default:
	}

	if c.parentChanFn == nil {
		c.Close()
		fmt.Printf("SendToParent: Layer %d has no parent channel to send to", c.GetLayerID())
		return fmt.Errorf("Layer %d has no parent channel to send to", c.GetLayerID())
	}
	parent := c.parentChanFn()
	for {
		select {
		case <-c.ctx.Done():
			fmt.Printf("SendToParent Layer %d: Context closed, not sending %T to parent\n", c.GetLayerID(), m)
			return nil
		case parent <- m:
			return nil
		}
	}
}

func (z *LayerStruct) GoRunFn(fn func()) {
	go fn()
}

func (z *LayerStruct) GoRun() {
	for {
		select {
		case <-z.ctx.Done():
			log.Println("MsgHandler: context done, exiting goRun")
			return
		case m := <-z.msgChan:

			// fmt.Printf("MsgHandler: Received message %T for LayerID %d Level %s\n", m, z.GetLayerID(), z.GetLayerLevel().String())

			err := z.mm.ProcessMsg(m)
			if err != nil {
				z.Log(fmt.Sprintf("ProcessMsg: DROP: %v", err))
				// panic(err)
			}
		}
	}
}
// -
// ConnectionHandler(z LayerInterface, m msg.Msg) error
// -
// Handles a connection message from the Pinger layer, or possibly a child layer
// -
func (z *LayerStruct) ConnectionHandler(m interfaces.MsgInterface) error {
	switch name := m.MsgName(); name {
	case interfaces.CONNECTION_UP:
		// z.SetUp()
		z.Up = true
	case interfaces.CONNECTION_DOWN:
		// z.SetUp()
		z.Up = false
	case interfaces.CONNECTION_LATENCY:
		// z.SetLatency(msg.GetLatency())
	case interfaces.CONNECTION_LOSSPCT:
		// z.SetLossPct(msg.GetLosspct())
	default:
		panic(fmt.Sprintf("ConnMgr: Unknown connection message type %s", name.String()))
	}
	return nil
}

func (z *LayerStruct) Log(log string) {
	fmt.Printf("%s[%d]: %s\n", z.GetLayerLevel().String(), z.GetLayerID(), log)
}
