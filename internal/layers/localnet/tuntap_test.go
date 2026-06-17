package localnet

import (
	"fmt"
	"net"
	"testing"

	"github.com/vishvananda/netlink"
)

func TestConfigureInterface_InvalidIP(t *testing.T) {
	name := "tap0"
	invalidIP := "invalid.ip.address"
	netmask := "255.0.0.0"

	err := configureInterface(name, invalidIP, netmask)
	if err == nil {
		t.Error("Expected error for invalid IP address, got nil")
	}
	if err.Error() != fmt.Sprintf("invalid IP address: %s", invalidIP) {
		t.Errorf("Expected specific error message, got: %v", err)
	}
}

func TestConfigureInterface_InvalidNetmask(t *testing.T) {
	name := "tap0"
	ipAddr := "127.0.1.1"
	invalidNetmask := "invalid.netmask"

	err := configureInterface(name, ipAddr, invalidNetmask)
	if err == nil {
		t.Error("Expected error for invalid netmask, got nil")
	}
	if err.Error() != fmt.Sprintf("invalid netmask: %s", invalidNetmask) {
		t.Errorf("Expected specific error message, got: %v", err)
	}
}

func TestConfigureInterface_NonIPv4Netmask(t *testing.T) {
	name := "tap0"
	ipAddr := "127.0.1.1"
	// Use an IPv6 netmask which should fail for IPv4
	ipv6Netmask := "ffff:ffff:ffff:ffff::"

	err := configureInterface(name, ipAddr, ipv6Netmask)
	if err == nil {
		t.Error("Expected error for non-IPv4 netmask, got nil")
	}
	if err.Error() != fmt.Sprintf("invalid IPv4 netmask: %s", ipv6Netmask) {
		t.Errorf("Expected specific error message, got: %v", err)
	}
}

// Skip if not running as root
func TestConfigureInterface_NonExistentInterface(t *testing.T) {
	// Validate network interface requires root privileges for network interface operations
	if err := CheckNetworkInterfacePermissions(); err != nil {
		t.Skipf("Skipping test: %v", err)
	}

	nonExistentName := "nonexistent_interface_12345"
	ipAddr := "127.0.1.1"
	netmask := "255.0.0.0"

	err := configureInterface(nonExistentName, ipAddr, netmask)
	if err == nil {
		t.Error("Expected error for non-existent interface, got nil")
	}
	expectedErrorPrefix := fmt.Sprintf("failed to find interface %s", nonExistentName)
	if err.Error()[:len(expectedErrorPrefix)] != expectedErrorPrefix {
		t.Errorf("Expected error message starting with '%s', got: %v", expectedErrorPrefix, err)
	}
}

// Helper functions

func cleanupInterface(t *testing.T, name string) {
	link, err := netlink.LinkByName(name)
	if err != nil {
		// Interface doesn't exist, which is fine
		return
	}

	// Remove the interface
	if err := netlink.LinkDel(link); err != nil {
		t.Logf("Warning: failed to cleanup interface %s: %v", name, err)
	}
}

func createDummyInterface(t *testing.T, name string) error {
	// Create a dummy interface for testing
	dummy := &netlink.Dummy{
		LinkAttrs: netlink.LinkAttrs{
			Name: name,
		},
	}

	return netlink.LinkAdd(dummy)
}

func verifyInterfaceConfiguration(t *testing.T, name, expectedIP, expectedNetmask string) error {
	// Get the interface
	link, err := netlink.LinkByName(name)
	if err != nil {
		return fmt.Errorf("failed to find interface %s: %v", name, err)
	}

	// Check if interface is up
	if link.Attrs().Flags&net.FlagUp == 0 {
		return fmt.Errorf("interface %s is not up", name)
	}

	// Get addresses
	addrs, err := netlink.AddrList(link, netlink.FAMILY_V4)
	if err != nil {
		return fmt.Errorf("failed to get addresses for interface %s: %v", name, err)
	}

	if len(addrs) == 0 {
		return fmt.Errorf("interface %s has no IPv4 addresses", name)
	}

	// Parse expected IP and netmask
	expectedIPNet := net.ParseIP(expectedIP)
	if expectedIPNet == nil {
		return fmt.Errorf("invalid expected IP: %s", expectedIP)
	}

	expectedMask := net.ParseIP(expectedNetmask)
	if expectedMask == nil {
		return fmt.Errorf("invalid expected netmask: %s", expectedNetmask)
	}

	maskBytes := []byte(expectedMask.To4())
	if maskBytes == nil {
		return fmt.Errorf("invalid IPv4 netmask: %s", expectedNetmask)
	}

	prefixLen, _ := net.IPv4Mask(maskBytes[0], maskBytes[1], maskBytes[2], maskBytes[3]).Size()
	expectedCIDR := fmt.Sprintf("%s/%d", expectedIP, prefixLen)

	// Check if any address matches
	found := false
	for _, addr := range addrs {
		if addr.IPNet.String() == expectedCIDR {
			found = true
			break
		}
	}

	if !found {
		return fmt.Errorf("interface %s does not have expected address %s", name, expectedCIDR)
	}

	return nil
}

// Skip if not running as root
func BenchmarkConfigureInterface(b *testing.B) {
	// Valiate network interface requires root privileges"ons
	if err := CheckNetworkInterfacePermissions(); err != nil {
		b.Skipf("Skipping benchmark: %v", err)
	}

	name := "bench_tap0"
	ipAddr := "127.0.1.1"
	netmask := "255.0.0.0"

	// Setup: create dummy interface
	if err := createDummyInterface(nil, name); err != nil {
		b.Fatalf("Failed to create dummy interface: %v", err)
	}
	defer cleanupInterface(nil, name)

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		// Use a unique name for each iteration to avoid conflicts
		uniqueName := fmt.Sprintf("%s_%d", name, i)
		if err := createDummyInterface(nil, uniqueName); err != nil {
			b.Fatalf("Failed to create dummy interface: %v", err)
		}

		err := configureInterface(uniqueName, ipAddr, netmask)
		if err != nil {
			b.Fatalf("configureInterface failed: %v", err)
		}

		cleanupInterface(nil, uniqueName)
	}
}

// Unit test that doesn't require root privileges
func TestIPAndNetmaskParsing(t *testing.T) {
	// Test valid IP and netmask parsing
	ipAddr := "127.0.1.1"
	netmask := "255.0.0.0"

	// Parse IP and netmask to create CIDR notation
	ip := net.ParseIP(ipAddr)
	if ip == nil {
		t.Fatalf("Failed to parse valid IP address: %s", ipAddr)
	}

	mask := net.ParseIP(netmask)
	if mask == nil {
		t.Fatalf("Failed to parse valid netmask: %s", netmask)
	}

	// Convert netmask to CIDR prefix length
	maskBytes := []byte(mask.To4())
	if maskBytes == nil {
		t.Fatalf("Failed to convert netmask to IPv4 bytes: %s", netmask)
	}

	prefixLen, _ := net.IPv4Mask(maskBytes[0], maskBytes[1], maskBytes[2], maskBytes[3]).Size()
	expectedPrefixLen := 8 // 255.0.0.0 should give /8
	if prefixLen != expectedPrefixLen {
		t.Errorf("Expected prefix length %d for netmask %s, got %d", expectedPrefixLen, netmask, prefixLen)
	}

	cidr := fmt.Sprintf("%s/%d", ipAddr, prefixLen)
	expectedCIDR := "127.0.1.1/8"
	if cidr != expectedCIDR {
		t.Errorf("Expected CIDR %s, got %s", expectedCIDR, cidr)
	}
}

func TestNetmaskToCIDRConversion(t *testing.T) {
	testCases := []struct {
		netmask        string
		expectedPrefix int
		description    string
	}{
		{"255.0.0.0", 8, "Class A netmask"},
		{"255.255.0.0", 16, "Class B netmask"},
		{"255.255.255.0", 24, "Class C netmask"},
		{"255.255.255.128", 25, "Half Class C netmask"},
		{"255.255.255.192", 26, "Quarter Class C netmask"},
		{"255.255.255.224", 27, "Eighth Class C netmask"},
		{"255.255.255.240", 28, "Sixteenth Class C netmask"},
		{"255.255.255.248", 29, "Thirty-second Class C netmask"},
		{"255.255.255.252", 30, "Sixty-fourth Class C netmask"},
		{"255.255.255.254", 31, "One-hundred-twenty-eighth Class C netmask"},
		{"255.255.255.255", 32, "Single host netmask"},
	}

	for _, tc := range testCases {
		t.Run(tc.description, func(t *testing.T) {
			mask := net.ParseIP(tc.netmask)
			if mask == nil {
				t.Fatalf("Failed to parse netmask: %s", tc.netmask)
			}

			maskBytes := []byte(mask.To4())
			if maskBytes == nil {
				t.Fatalf("Failed to convert netmask to IPv4 bytes: %s", tc.netmask)
			}

			prefixLen, _ := net.IPv4Mask(maskBytes[0], maskBytes[1], maskBytes[2], maskBytes[3]).Size()
			if prefixLen != tc.expectedPrefix {
				t.Errorf("Expected prefix length %d for netmask %s, got %d", tc.expectedPrefix, tc.netmask, prefixLen)
			}
		})
	}
}
