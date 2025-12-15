package stealth

import (
	"fmt"
	"math/rand"

	"github.com/go-rod/rod"
)

// ScrollLikeHuman scrolls the page in small, variable steps
func ScrollLikeHuman(page *rod.Page) error {
	// Number of scroll actions (human-like)
	steps := rand.Intn(6) + 4 // 4–9 scrolls

	for i := 0; i < steps; i++ {
		// Random scroll distance (100px – 400px)
		distance := rand.Intn(300) + 100

		// Execute scroll DOWN
		_, err := page.Evaluate(&rod.EvalOptions{
			JS: fmt.Sprintf("window.scrollBy(0, %d)", distance),
		})
		if err != nil {
			return err
		}

		// Pause to simulate reading
		ThinkPause()

		// Occasionally scroll UP slightly (human correction)
		if rand.Float64() < 0.25 {
			back := rand.Intn(80) + 40
			_, err := page.Evaluate(&rod.EvalOptions{
				JS: fmt.Sprintf("window.scrollBy(0, -%d)", back),
			})
			if err != nil {
				return err
			}
			MicroPause()
		}
	}

	return nil
}
