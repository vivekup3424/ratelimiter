package main

import "testing"

func TestBurstThenReject(t *testing.T) {
	b := NewTokenBucket(3, 1)

	// The bucket starts full, so the first 3 requests use up the 3 tokens.
	for i := 1; i <= 3; i++ {
		if !b.Allow() {
			t.Fatalf("request %d: want allowed, got rejected", i)
		}
	}

	// The bucket is now empty, so the 4th request must be rejected.
	if b.Allow() {
		t.Fatal("request 4: want rejected, got allowed")
	}
}
