package stealth

import (
	"errors"
	"math/rand"
	"time"
)

type Schedule struct {
	startHour int
	endHour   int
}

// NewSchedule defines allowed working hours (local time)
func NewSchedule(startHour, endHour int) *Schedule {
	return &Schedule{
		startHour: startHour,
		endHour:   endHour,
	}
}

// Allow checks if current time is within working window
func (s *Schedule) Allow() error {
	now := time.Now()
	hour := now.Hour()

	if hour < s.startHour || hour >= s.endHour {
		return errors.New("outside allowed activity window")
	}

	// Random break simulation (humans step away)
	if rand.Float64() < 0.15 {
		randomBreak()
	}

	return nil
}

// randomBreak simulates coffee / distraction breaks
func randomBreak() {
	// 3–10 minute break
	delay := time.Duration(rand.Intn(7)+3) * time.Minute
	time.Sleep(delay)
}
