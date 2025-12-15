package stealth

import (
	"errors"
	"math/rand"
	"sync"
	"time"
)

type RateLimiter struct {
	mu sync.Mutex

	dailyLimit   int
	hourlyLimit  int
	dailyCount   int
	hourlyCount  int

	lastHourReset time.Time
	lastDayReset  time.Time
}

// NewRateLimiter creates a new limiter with human-safe limits
func NewRateLimiter(daily, hourly int) *RateLimiter {
	now := time.Now()
	return &RateLimiter{
		dailyLimit:   daily,
		hourlyLimit:  hourly,
		lastHourReset: now,
		lastDayReset:  now,
	}
}

// Allow checks whether an action can be performed
func (r *RateLimiter) Allow() error {
	r.mu.Lock()
	defer r.mu.Unlock()

	now := time.Now()

	// Reset hourly counter
	if now.Sub(r.lastHourReset) >= time.Hour {
		r.hourlyCount = 0
		r.lastHourReset = now
	}

	// Reset daily counter
	if now.Sub(r.lastDayReset) >= 24*time.Hour {
		r.dailyCount = 0
		r.lastDayReset = now
	}

	if r.hourlyCount >= r.hourlyLimit {
		return errors.New("hourly limit reached")
	}

	if r.dailyCount >= r.dailyLimit {
		return errors.New("daily limit reached")
	}

	// Increment counters
	r.hourlyCount++
	r.dailyCount++

	// Human cooldown after action
	humanCooldown()

	return nil
}

// humanCooldown simulates fatigue and pacing
func humanCooldown() {
	// 20s – 90s cooldown
	delay := time.Duration(rand.Intn(70)+20) * time.Second
	time.Sleep(delay)
}
