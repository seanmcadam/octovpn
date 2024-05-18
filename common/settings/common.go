package settings

import (
	"fmt"

	"github.com/seanmcadam/loggy"
)

type ConfigNameType string
type ConfigHostType string
type ConfigAuthType string
type ConfigInterfaceType string
type ConfigProtoType string
type ConfigEndpointNameType string
type ConfigIPv4Type string
type ConfigIPv6Type string
type ConfigPortType uint16
type ConfigMtuType uint16

const TUN ConfigInterfaceType = "tun"
const TAP ConfigInterfaceType = "tap"
const TCP ConfigProtoType = "tcp"
const TCP4 ConfigProtoType = "tcp4"
const TCP6 ConfigProtoType = "tcp6"
const UDP ConfigProtoType = "udp"
const UDP4 ConfigProtoType = "udp4"
const UDP6 ConfigProtoType = "udp6"
const ConfigMtuMin ConfigMtuType = 512
const ConfigMtuMax ConfigMtuType = 1520
const ConfigPortMin ConfigPortType = 1024
const ConfigPortMax ConfigPortType = 65534

func (n ConfigNameType) validateFatal() {
	if err := n.validate(); err != nil {
		loggy.Fatalf("")
	}
}
func (n ConfigNameType) validate() error {
	if len(n) == 0 {
		return fmt.Errorf("Empty Name Value")
	}
	return nil
}

func (n ConfigHostType) validateFatal() {
	if err := n.validate(); err != nil {
		loggy.Fatalf("")
	}
}
func (n ConfigHostType) validate() error {
	if len(n) == 0 {
		return fmt.Errorf("Empty Host Value")
	}
	return nil
}

func (n ConfigAuthType) validateFatal() {
	if err := n.validate(); err != nil {
		loggy.Fatalf("")
	}
}
func (n ConfigAuthType) validate() error {
	if len(n) == 0 {
		return fmt.Errorf("Empty Auth Value")
	}
	return nil
}

func (n ConfigMtuType) validateFatal() {
	if err := n.validate(); err != nil {
		loggy.Fatalf("")
	}
}
func (mtu ConfigMtuType) validate() (err error) {

	if mtu < ConfigMtuMin || mtu > ConfigMtuMax {
		return loggy.Errf("MTU Size:%d outside the MIN/MAX boundries %d/%d", mtu, ConfigMtuMin, ConfigMtuMax)
	}

	return nil
}

func (n ConfigPortType) validateFatal() {
	if err := n.validate(); err != nil {
		loggy.Fatalf("")
	}
}
func (port ConfigPortType) validate() (err error) {

	if port < ConfigPortMin || port > ConfigPortMax {
		return loggy.Errf("MTU Size:%d outside the MIN/MAX boundries %d/%d", port, ConfigPortMin, ConfigPortMax)
	}

	return nil
}

func (n ConfigProtoType) validateFatal() {
	if err := n.validate(); err != nil {
		loggy.Fatalf("")
	}
}
func (proto ConfigProtoType) validate() (err error) {
	if string(proto) == "" {
		return loggy.Errf("Protocol Required")
	}

	switch proto {
	case TCP:
	case TCP4:
	case TCP6:
	case UDP:
	case UDP4:
	case UDP6:
	default:
		return loggy.Errf("Unknown Protocol:%s", proto)
	}

	return nil
}

func (c ConfigEndpointNameType) String() string {
	return string(c)
}
func (c ConfigProtoType) String() string {
	return string(c)
}
