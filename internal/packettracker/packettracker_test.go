package packettracker

import (
	"context"
	"octovpn/internal/msg"
	"testing"
)

func TestNewTracker(t *testing.T) {
	ctx := context.Background()
	tracker := NewPacketTracker(ctx)

	if tracker == nil {
		t.Fatal("NewTracker returned nil")
	}

	if tracker.entries == nil {
		t.Error("entries map not initialized")
	}
}

func TestPacketEntry(t *testing.T) {
	ctx := context.Background()
	tracker := NewPacketTracker(ctx)

	noop, err := msg.NewNoop()
	if err != nil {
		t.Fatal(err)
	}

	err = tracker.NewEntry(noop)
	if err != nil {
		t.Errorf("PacketEntry failed: %v", err)
	}

	if tracker.count != 1 {
		t.Errorf("Expected count 1, got %d", tracker.count)
	}
}

func TestPacketResendTime(t *testing.T) {
	ctx := context.Background()
	tracker := NewPacketTracker(ctx)

	// sendTime := time.Now()
	noop, err := msg.NewNoop()
	if err != nil {
		t.Fatal(err)
	}
	err = tracker.NewEntry(noop)
	if err != nil {
		t.Fatal(err)
	}

	// resendTime := sendTime.Add(500 * time.Millisecond)
	err = tracker.PacketResend(noop)
	if err != nil {
		t.Errorf("PacketResendTime failed: %v", err)
	}

	// recvTime := sendTime.Add(100 * time.Millisecond)
	err = tracker.Recv(noop)
	if err != nil {
		t.Errorf("PacketResendTime failed: %v", err)
	}
}
