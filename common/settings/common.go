package settings

import (
	"fmt"
	"time"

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
type ConfigPingFreqType time.Duration
type ConfigPingTimeoutType time.Duration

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

var True bool = true
var False bool = false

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

func (n ConfigPingFreqType) validateFatal() {
	if err := n.validate(); err != nil {
		loggy.Fatalf("")
	}
}
func (freq *ConfigPingFreqType) validate() (err error) {
	if freq != nil && (*freq < ConfigPingFreqType(PING_MIN_FREQ_MS) || *freq > ConfigPingFreqType(PING_MAX_FREQ_MS)) {
		return fmt.Errorf("Ping Freq:%d out of range %d<>%d ", *freq, PING_MIN_FREQ_MS, PING_MAX_FREQ_MS)
	}
	return nil
}

func (n ConfigPingTimeoutType) validateFatal() {
	if err := n.validate(); err != nil {
		loggy.Fatalf("")
	}
}
func (to *ConfigPingTimeoutType) validate() (err error) {
	if to != nil && (*to < ConfigPingTimeoutType(PING_MIN_TIMEOUT_MS) || *to > ConfigPingTimeoutType(PING_MAX_TIMEOUT_MS)) {
		return fmt.Errorf("Ping Timeout:%d out of range %d<>%d ", *to, PING_MIN_TIMEOUT_MS, PING_MAX_TIMEOUT_MS)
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
