package matrix

import (
	"github.com/seanmcadam/octovpn/interfaces"
)

type TestLayer struct {
}

func newTestLayer() *TestLayer {
	return &TestLayer{}
}

func (tl *TestLayer) Serial() uint64 { return 0 }
func (tl *TestLayer) Id() string     { return "" }
func (tl *TestLayer) ParentChan() chan interfaces.BufferInterface {
	return make(chan interfaces.BufferInterface)
}
func (tl *TestLayer) Send(interfaces.BufferInterface) error    { return nil }
func (tl *TestLayer) AddChild(interfaces.LayerInterface) error { return nil }
func (tl *TestLayer) Close()                                   {}
func (tl *TestLayer) DoneChan() <-chan struct{}                { return make(<-chan struct{}) }
