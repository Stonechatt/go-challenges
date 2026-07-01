package tokenbucket

import (
	"math"
	"sync"
	"time"
)

type TokenBucket struct {
	capacity   int       // total bucket capacity
	rate       int       // as tokens per second
	count      int       // current count of tokens in bucket
	lastRefill time.Time // time of last refil
	mutex      sync.Mutex
}

func NewTokenBucket(capacity, rate int) *TokenBucket {
	return &TokenBucket{
		capacity:   capacity,
		rate:       rate,
		count:      capacity,
		lastRefill: time.Now(),
		// empty fields are automatically assigend to zero value, and a mutex is usable as-is
	}
}

// lazy refiller
func (tb *TokenBucket) refill() {
	now := time.Now()
	elapsed := now.Sub(tb.lastRefill)

	tokensToAdd := int(elapsed.Seconds() * float64(tb.rate))

	if tokensToAdd > 0 {
		tb.count = int(math.Min((float64(tb.count + tokensToAdd)), float64(tb.capacity)))
	}
}

func (tb *TokenBucket) Take(amount int) bool {
	tb.mutex.Lock()
	defer tb.mutex.Unlock()

	tb.refill()

	if tb.count >= amount {
		tb.count -= amount
		return true
	}

	return false
}

func (tb *TokenBucket) TakeWithTimeout(amount int, maxTimeout time.Duration) bool {
	tb.mutex.Lock()

	tb.refill()

	if tb.count >= amount {
		tb.count -= amount
		return true
	}

	neededTokens := amount - tb.count
	neededTime := time.Duration(neededTokens*tb.rate) * time.Second

	if neededTime > (maxTimeout * time.Second) {
		return false
	}

	wait

	// 3 tokens/sec * 10 sec = 30 tokens -> duration (s) = needed tokens (tokens) / rate (tokens/sec)
	// 							  =	20 tokens -> x duration = 20 tokens / rate
}
