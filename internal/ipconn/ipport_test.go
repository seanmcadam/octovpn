package ipconn

import (
	"net"
	"testing"
)

func TestNewIPPort_Valid(t *testing.T) {
	ip := &net.IPAddr{IP: net.ParseIP("192.168.1.1")}
	port := IPPortType(8080)
	proto := IPProtoTCP

	ipPort, err := NewIPPort(proto, ip, port)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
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
	_, err := NewIPPort(IPProtoTCP, nil, IPPortType(8080))
	if err == nil {
		t.Fatal("expected error for nil IP")
	}
}

func TestNewIPPort_InvalidPort(t *testing.T) {
	ip := &net.IPAddr{IP: net.ParseIP("192.168.1.1")}
	_, err := NewIPPort(IPProtoTCP, ip, 0)
	if err == nil {
		t.Fatal("expected error for port 0")
	}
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
	_, err := NewIPPortHost(IPProtoTCP, "", 8080)
	if err == nil {
		t.Fatal("expected error for empty host")
	}
}

func TestNewIPPortHost_InvalidPort(t *testing.T) {
	_, err := NewIPPortHost(IPProtoTCP, "127.0.0.1", 0)
	if err == nil {
		t.Fatal("expected error for port 0")
	}
}

func TestNewIPPortHost_InvalidHost(t *testing.T) {
	_, err := NewIPPortHost(IPProtoTCP, "invalid_host_name", 8080)
	if err == nil {
		t.Fatal("expected error for invalid host")
	}
}
