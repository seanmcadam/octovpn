package settings

import (
	"encoding/json"

	"github.com/seanmcadam/loggy"
)

var mtu ConfigMtuType = 1520
var port ConfigPortType = 2000
var auth = ConfigAuthType("authstring")
var ipv4 = ConfigIPv4Type("1.2.3.4/24")
var ipv6 = ConfigIPv6Type("fe80::1/64")
var freq = ConfigPingFreqType(PING_DEFAULT_FREQ_MS)
var to = ConfigPingTimeoutType(PING_DEFAULT_TIMEOUT_MS)

var cli1 = ConfigConnectionStruct{
	Name:     ConfigNameType("Client1"),
	Proto:    ConfigProtoType("tcp"),
	Host:     ConfigHostType("localhost"),
	Port:     port,
	Mtu:      &mtu,
	Auth:     &auth,
	Inactive: &False,
	Ping: &ConfigPingStruct{
		FrequencyMS: &freq,
		TimeoutMS:   &to,
		Inactive:    &False,
	},
	NoStatus:  &False,
	NoTracker: &False,
}

var srv1 = ConfigConnectionStruct{
	Name:     ConfigNameType("Server1"),
	Server:   &True,
	Proto:    ConfigProtoType("tcp"),
	Host:     ConfigHostType("localhost"),
	Port:     port,
	Mtu:      &mtu,
	Auth:     &auth,
	Inactive: &False,
}

var cssrv1 = ConfigConnMgrStruct{
	Name:       "Connection1Srv1",
	Connection: []ConfigConnectionStruct{srv1},
	Mtu:        &mtu,
	Inactive:   &False,
}

var cscli1 = ConfigConnMgrStruct{
	Name:       "Connection1Cli1",
	Connection: []ConfigConnectionStruct{cli1},
	Mtu:        &mtu,
	Inactive:   &False,
}

var css = ConfigSiteStruct{
	Name:     "Site1",
	Connmgr:  []ConfigConnMgrStruct{cssrv1, cscli1},
	Mtu:      &mtu,
	Inactive: &False,
}

var cts = ConfigTransportStruct{
	Name:      "Transport1",
	Interface: "tap",
	IPv4:      &ipv4,
	IPv6:      &ipv6,
	Inactive:  &False,
}

var crs = ConfigRouterStruct{
	Name:       "ExampleNodeName",
	Sites:      []ConfigSiteStruct{css},
	Transports: []ConfigTransportStruct{cts},
}

func Example() string {

	//by, err := json.Marshal(&crs)
	by, err := json.MarshalIndent(&crs, "", "  ")
	if err != nil {
		loggy.Fatalf("Marshal error:%s", err)
	}

	return string(by)
}
