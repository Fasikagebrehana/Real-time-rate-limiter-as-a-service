// we gonna have 3 tests:
// 1. if it allows requests when there are tokens available
// 2. Does it block requests when it should
// 3. Does the refull works as expected

package limiter

import (
	"testing"
	"time"
)

func TestAllowsUnderLimit(t *testing.T) {
	// bucket with capacity of max 5 tokens and refills 1 token per second
	bucket := NewTokenBucket(1, 5)

	// the first 5 requests should be allowed
	for i := 0; i < 5; i++ {
		if !bucket.Allow() {
			t.Errorf("Expected request %d to be allowed, but it was blocked", i+1)
		}
	}
}

// second function to test if it blocks requests when it exceeds the limit

func TestBlocksOverLimit(t *testing.T) {

	bucket := NewTokenBucket(1, 3)

	bucket.Allow() // 1 token used
	bucket.Allow() // 2 tokens used
	bucket.Allow() // 3 tokens used

	// if it allows the 4th request then it should be a failure
	if bucket.Allow() {
		t.Error("Expected request to be blocked, but it was allowed")
	}
}

// third function to test if the refill works as expected
func TestRefillsOverTime(t *testing.T) {
	bucket := NewTokenBucket(10, 5)

	// use all tokens
	for i := 0; i < 5; i++ {
		bucket.Allow()
	}
	
	// wait for 500 milliseconds to allow for refills
	time.Sleep(500 * time.Millisecond)
	if !bucket.Allow() {
		t.Error("Expected request to be allowed after refill, but it was blocked")
	}
}
