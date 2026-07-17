// purpose of this file is given these numbers, is a request allowed?
package limiter

import (
	"sync"
	"time"
)

// TokenBucket is the bouncer. It holds the state of one client
type TokenBucket struct {
	tokens     float64
	maxTokens  float64
	lastRefill time.Time
	refillRate float64
	mu         sync.Mutex // prevents two requests from grabbing the same token simultaneously

}

func NewTokenBucket(rate, burst float64) *TokenBucket {
	return &TokenBucket{
		tokens:     burst,
		maxTokens:  burst,
		lastRefill: time.Now(),
		refillRate: rate,
	}
}

// we need a function that checks if the request is allowed or not
func (tb *TokenBucket) Allow() bool {
	tb.mu.Lock()         // lock so only one request can access the bucket at a time
	defer tb.mu.Unlock() // unlock after we're done

	tb.refill() // add tokens earned since the last request
	if tb.tokens >= 1 {
		tb.tokens -= 1
		// redis.eval(luaScript, clientID) // consume a token
		return true    // allow the request
	}
	return false // not enough tokens, reject the request
}

// refill adds tokens based on how much time has passed since last call
func (tb *TokenBucket) refill() {
	now := time.Now()
	elapsed := now.Sub(tb.lastRefill).Seconds() // seconds since last refill

	tokensToAdd := elapsed * tb.refillRate // e.g. 0.5s * 10/s = 5 tokens
	tb.tokens += tokensToAdd

	if tb.tokens > tb.maxTokens {
		tb.tokens = tb.maxTokens // cap at max, don't overflow
	}

	tb.lastRefill = now
}
