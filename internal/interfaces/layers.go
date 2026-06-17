package interfaces

import "fmt"

type LayerIDType uint32
type LayerLevelType uint8

// -
// NewLayer( Parent chan msg.Msg, other data )
//
// -
type LayerInterface interface {
	Msg(MsgInterface) error        // Feeds a message to the layer input MsgChan
	GetLayerLevel() LayerLevelType // What Am I
	GetLayerID() LayerIDType       // Who am I (unique instance)
	Close()                        // Cancels the layer's context
	IsUp() bool                    // Returns true if the layer is up
	Done() <-chan struct{}         // Returns the done channel for the layer
}

const (
	LayerLevelNone LayerLevelType = iota
	LayerLevelPinger
	LayerLevelTracker
	LayerLevelTcpClient
	LayerLevelTcpListen
	LayerLevelUdpClient
	LayerLevelUdpListen
	LayerLevelGreClient
	LayerLevelGreListen
	LayerLevelConnMgr
	LayerLevelTransport
	LayerLevelSite
	LayerLevelRouter
	LayerLevelTun
	LayerLevelTap
	LayerLevelSink
	LayerLevelTest
	LayerLevelMax
)

var LayerClosedErr error = fmt.Errorf("Layer Closed")

func (z LayerLevelType) String() string {
	switch z {
	case LayerLevelNone:
		return "None"
	case LayerLevelPinger:
		return "Pinger"
	case LayerLevelTracker:
		return "Tracker"
	case LayerLevelTcpClient:
		return "TCP Client"
	case LayerLevelTcpListen:
		return "TCP Listen"
	case LayerLevelUdpClient:
		return "UDP Client"
	case LayerLevelUdpListen:
		return "UDP Listen"
	case LayerLevelGreClient:
		return "GRE Client"
	case LayerLevelGreListen:
		return "GRE Listen"
	case LayerLevelConnMgr:
		return "Connection Manager"
	case LayerLevelTransport:
		return "Transport"
	case LayerLevelSite:
		return "Site"
	case LayerLevelRouter:
		return "Router"
	case LayerLevelTun:
		return "Tun"
	case LayerLevelTap:
		return "Tap"
	case LayerLevelTest:
		return "Test"
	case LayerLevelSink:
		return "Sink"
	case LayerLevelMax:
		return "Max"
	default:
		return fmt.Sprintf("UNKNOWN LEVEL: %d", z)
	}
}
