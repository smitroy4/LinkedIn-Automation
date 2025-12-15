package stealth

import (
	"math/rand"
	"time"
)

func init() {
	rand.Seed(time.Now().UnixNano())
}

// ThinkPause simulates human thinking before an action
func ThinkPause() {
	// 400ms – 1200ms
	delay := time.Duration(rand.Intn(800)+400) * time.Millisecond
	time.Sleep(delay)
}

// MicroPause simulates short hesitation between small actions
func MicroPause() {
	// 80ms – 250ms
	delay := time.Duration(rand.Intn(170)+80) * time.Millisecond
	time.Sleep(delay)
}

// LongPause simulates distraction or reading
func LongPause() {
	// 2s – 5s
	delay := time.Duration(rand.Intn(3000)+2000) * time.Millisecond
	time.Sleep(delay)
}
