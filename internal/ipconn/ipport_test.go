package ipconn

import (
	"net"
	"testing"
)

func TestNewIPPort_Valid(t *testing.T) {
	ip := &net.IPAddr{IP: net.ParseIP("192.168.1.1")}
	port := IPPortType(8080)
	proto := IPProtoTCP

	ipPort := NewIPPort(proto, ip, port)
	if ipPort == nil {
		t.Fatal("Expected non-nil IPPortStruct")
	}
	if ipPort.IP.IP.String() != "192.168.1.1" {
		t.Errorf("Expected IP 192.168.1.1, got %v", ipPort.IP)
	}
	if ipPort.Port != 8080 {
		t.Errorf("Expected port 8080, got %v", ipPort.Port)
	}
	if ipPort.Proto != IPProtoTCP {
		t.Errorf("Expected proto %v, got %v", IPProtoTCP, ipPort.Proto)
	}
}

func TestNewIPPort_NilIP(t *testing.T) {
	defer func() {
		if r := recover(); r == nil {
			t.Error("Expected fatal log on nil IP")
		}
	}()
	NewIPPort(IPProtoTCP, nil, IPPortType(8080))
}

func TestNewIPPort_InvalidPort(t *testing.T) {
	defer func() {
		if r := recover(); r == nil {
			t.Error("Expected fatal log on port 0")
		}
	}()
	ip := &net.IPAddr{IP: net.ParseIP("192.168.1.1")}
	NewIPPort(IPProtoTCP, ip, 0)
}

func TestNewIPPortHost_Valid(t *testing.T) {
	port := IPPortType(8080)
	proto := IPProtoTCP
	host := "127.0.0.1"

	ipPort, err := NewIPPortHost(proto, host, port)
	if err != nil {
		t.Fatalf("Unexpected error: %v", err)
	}
	if ipPort == nil {
		t.Fatal("Expected non-nil IPPortStruct")
	}
	if ipPort.IP.IP.String() != "127.0.0.1" {
		t.Errorf("Expected IP 127.0.0.1, got %v", ipPort.IP)
	}
	if ipPort.Port != 8080 {
		t.Errorf("Expected port 8080, got %v", ipPort.Port)
	}
	if ipPort.Proto != IPProtoTCP {
		t.Errorf("Expected proto %v, got %v", IPProtoTCP, ipPort.Proto)
	}
}

func TestNewIPPortHost_EmptyHost(t *testing.T) {
	defer func() {
		if r := recover(); r == nil {
			t.Error("Expected fatal log on empty host")
		}
	}()
	NewIPPortHost(IPProtoTCP, "", 8080)
}

func TestNewIPPortHost_InvalidPort(t *testing.T) {
	defer func() {
		if r := recover(); r == nil {
			t.Error("Expected fatal log on port 0")
		}
	}()
	NewIPPortHost(IPProtoTCP, "127.0.0.1", 0)
}

func TestNewIPPortHost_InvalidHost(t *testing.T) {
	defer func() {
		if r := recover(); r == nil {
			t.Error("Expected fatal log on invalid host")
		}
	}()
	NewIPPortHost(IPProtoTCP, "invalid_host_name", 8080)
}
