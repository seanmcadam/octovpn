package settings

type ConfigProtoType string
type ConfigPortType uint16
type ConfigEndpointNameType string
type ConfigMtuType uint16
type ConfigWidthType uint8

const TCP ConfigProtoType = "tcp"
const TCP4 ConfigProtoType = "tcp4"
const TCP6 ConfigProtoType = "tcp6"
const UDP ConfigProtoType = "udp"
const UDP4 ConfigProtoType = "udp4"
const UDP6 ConfigProtoType = "udp6"
const ConfigMtuMin ConfigMtuType = 800
const ConfigMtuMax ConfigMtuType = 1500
const ConfigPortMin ConfigPortType = 1024
const ConfigPortMax ConfigPortType = 65534
