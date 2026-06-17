package localnet

import (
	"fmt"
	"io"
	"net"
	"os"
	"syscall"
	"unsafe"

	"github.com/vishvananda/netlink"
)

const (
	TUNSETIFF = 0x400454ca // Linux ioctl for TUNSETIFF
)

// CheckNetworkInterfacePermissions validates if the current user has permissions
// to manipulate network interfaces. This should be called before attempting
// any network interface operations.
func CheckNetworkInterfacePermissions() error {
	// Method 1: Check if running as root (effective UID = 0)
	if os.Geteuid() == 0 {
		return nil // Root user has all permissions
	}

	// Method 2: Check for CAP_NET_ADMIN capability
	if hasCapNetAdmin() {
		return nil
	}

	// Method 3: Try to open a netlink socket (this will fail if no permissions)
	if canOpenNetlinkSocket() {
		return nil
	}

	return fmt.Errorf("insufficient permissions: need root privileges or CAP_NET_ADMIN capability to manipulate network interfaces")
}

// hasCapNetAdmin checks if the process has CAP_NET_ADMIN capability
func hasCapNetAdmin() bool {
	// Try to create a netlink socket - this requires CAP_NET_ADMIN
	conn, err := syscall.Socket(syscall.AF_NETLINK, syscall.SOCK_RAW, syscall.NETLINK_ROUTE)
	if err != nil {
		return false
	}
	defer syscall.Close(conn)
	return true
}

// canOpenNetlinkSocket tests if we can actually use netlink functionality
func canOpenNetlinkSocket() bool {
	// Try to list network links - this requires network interface permissions
	_, err := netlink.LinkList()
	return err == nil
}

// OpenTapDevice opens a TAP network device with the specified IP address and netmask
// Returns a file descriptor to the TAP device
func OpenTapDevice(name, ipAddr, netmask string) (io.ReadWriteCloser, error) {
	// Check permissions before attempting network operations
	if err := CheckNetworkInterfacePermissions(); err != nil {
		return nil, fmt.Errorf("permission check failed: %v", err)
	}

	// Open /dev/net/tun
	fd, err := syscall.Open("/dev/net/tun", syscall.O_RDWR, 0)
	if err != nil {
		return nil, fmt.Errorf("failed to open /dev/net/tun: %v", err)
	}

	// Setup ioctl request structure
	var req struct {
		name  [16]byte
		flags uint16
	}
	copy(req.name[:], name)
	req.flags = syscall.IFF_TAP | syscall.IFF_NO_PI

	// Create the TAP interface
	_, _, errno := syscall.Syscall(syscall.SYS_IOCTL, uintptr(fd), TUNSETIFF, uintptr(unsafe.Pointer(&req)))
	if errno != 0 {
		syscall.Close(fd)
		return nil, fmt.Errorf("failed to create TAP interface: %v", errno)
	}

	// Convert file descriptor to Go file
	tapFile := os.NewFile(uintptr(fd), name)

	// Configure the interface with IP address and bring it up
	if err := configureInterface(name, ipAddr, netmask); err != nil {
		tapFile.Close()
		return nil, fmt.Errorf("failed to configure interface: %v", err)
	}

	return tapFile, nil
}

// configureInterface sets the IP address and brings up the TAP interface
func configureInterface(name, ipAddr, netmask string) error {
	// Parse IP and netmask to create CIDR notation
	ip := net.ParseIP(ipAddr)
	if ip == nil {
		return fmt.Errorf("invalid IP address: %s", ipAddr)
	}

	mask := net.ParseIP(netmask)
	if mask == nil {
		return fmt.Errorf("invalid netmask: %s", netmask)
	}

	// Convert netmask to CIDR prefix length
	maskBytes := []byte(mask.To4())
	if maskBytes == nil {
		return fmt.Errorf("invalid IPv4 netmask: %s", netmask)
	}

	prefixLen, _ := net.IPv4Mask(maskBytes[0], maskBytes[1], maskBytes[2], maskBytes[3]).Size()

	// Get the interface by name
	link, err := netlink.LinkByName(name)
	if err != nil {
		return fmt.Errorf("failed to find interface %s: %v", name, err)
	}

	// Create the address
	addr := &netlink.Addr{
		IPNet: &net.IPNet{
			IP:   ip,
			Mask: net.CIDRMask(prefixLen, 32),
		},
	}

	// Add the address to the interface
	if err := netlink.AddrAdd(link, addr); err != nil {
		return fmt.Errorf("failed to add IP address to interface: %v", err)
	}

	// Bring the interface up
	if err := netlink.LinkSetUp(link); err != nil {
		return fmt.Errorf("failed to bring interface up: %v", err)
	}

	return nil
}
