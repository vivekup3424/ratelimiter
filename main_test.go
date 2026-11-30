package main

import (
	"testing"
	"time"
)

func TestBurstThenReject(t *testing.T) {
	b := NewTokenBucket(3, 1)
	start := b.lastRefill

	for i := 1; i <= 3; i++ {
		if !b.AllowAt(start) {
			t.Fatalf("request %d: want allowed, got rejected", i)
		}
	}

	if b.AllowAt(start) {
		t.Fatal("request 4: want rejected, got allowed")
	}
}

func TestRefill(t *testing.T) {
	b := NewTokenBucket(3, 1)
	start := b.lastRefill

	for i := 0; i < 3; i++ {
		b.AllowAt(start)
	}

	if b.AllowAt(start.Add(500 * time.Millisecond)) {
		t.Fatal("after 0.5s: want rejected, got allowed")
	}

	if !b.AllowAt(start.Add(1 * time.Second)) {
		t.Fatal("after 1s: want allowed, got rejected")
	}

	if b.AllowAt(start.Add(1 * time.Second)) {
		t.Fatal("after 1s, second request: want rejected, got allowed")
	}
}
