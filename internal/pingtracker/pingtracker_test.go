package pingtracker

import (
	"context"
	"testing"
	"time"
)

func TestNewTracker(t *testing.T) {
	ctx := context.Background()
	tracker := NewTracker(ctx)

	if tracker == nil {
		t.Fatal("NewTracker returned nil")
	}

	if tracker.entries == nil {
		t.Error("entries map not initialized")
	}
}

func TestPingEntry(t *testing.T) {
	ctx := context.Background()
	tracker := NewTracker(ctx)

	err := tracker.PingEntry(123, time.Now())
	if err != nil {
		t.Errorf("PingEntry failed: %v", err)
	}

	if tracker.count != 1 {
		t.Errorf("Expected count 1, got %d", tracker.count)
	}
}

func TestPongEntry(t *testing.T) {
	ctx := context.Background()
	tracker := NewTracker(ctx)

	sendTime := time.Now()
	err := tracker.PingEntry(123, sendTime)
	if err != nil {
		t.Fatal(err)
	}

	recvTime := sendTime.Add(100 * time.Millisecond)
	err = tracker.PongEntry(123, recvTime)
	if err != nil {
		t.Errorf("PongEntry failed: %v", err)
	}
}
