package settings

import (
	"encoding/json"

	"github.com/seanmcadam/loggy"
)

var mtu ConfigMtuType = 1520
var port ConfigPortType = 2000
var auth = "authstring"
var inactive = false
var ipv4 = ConfigIPv4Type("1.2.3.4")
var ipv6 = ConfigIPv6Type("fe80::1")

var cli1 = ConfigConnectionStruct{
	Name:     "Client1",
	Proto:    "tcp",
	Host:     "localhost",
	Port:     port,
	Mtu:      &mtu,
	Auth:     &auth,
	Inactive: &inactive,
}

var srv1 = ConfigConnectionStruct{
	Name:     "Server1",
	Proto:    "tcp",
	Host:     "localhost",
	Port:     port,
	Mtu:      &mtu,
	Auth:     &auth,
	Inactive: &inactive,
}

var cs = ConfigConnMgrStruct{
	Name:     "Connection1",
	Servers:  []ConfigConnectionStruct{srv1},
	Clients:  []ConfigConnectionStruct{cli1},
	Mtu:      &mtu,
	Inactive: &inactive,
}

var css = ConfigSiteStruct{
	Name:     "Site1",
	Connmgr:  []ConfigConnMgrStruct{cs},
	Mtu:      &mtu,
	Inactive: &inactive,
}

var cts = ConfigTransportStruct{
	Name:      "Transport1",
	Interface: "tap",
	IPv4:      &ipv4,
	IPv6:      &ipv6,
	Inactive:  &inactive,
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
