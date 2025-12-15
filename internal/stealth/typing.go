package stealth

import (
	"math/rand"
	"time"

	"github.com/go-rod/rod"
)

// TypeLikeHuman types text character by character
// with random delays to simulate human typing
func TypeLikeHuman(el *rod.Element, text string) error {
	rand.Seed(time.Now().UnixNano())

	for _, ch := range text {
		// Send one character
		if err := el.Input(string(ch)); err != nil {
			return err
		}

		// Random delay between keystrokes (50–180ms)
		delay := time.Duration(rand.Intn(130)+50) * time.Millisecond
		time.Sleep(delay)
	}

	return nil
}
