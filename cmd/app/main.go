package main

import (
	"log"
	"os"
	"time"

	"github.com/joho/godotenv"

	"linkedin-automation/internal/auth"
	"linkedin-automation/internal/browser"
	"linkedin-automation/internal/config"
	"linkedin-automation/internal/storage"
	"linkedin-automation/internal/stealth"
)

func main() {
	// --------------------------------------------------
	// Load environment variables from .env (if present)
	// --------------------------------------------------
	_ = godotenv.Load()

	// --------------------------------------------------
	// Load application config
	// --------------------------------------------------
	cfg, err := config.Load("configs/config.yaml")
	if err != nil {
		log.Fatalf("Config load failed: %v", err)
	}

	// --------------------------------------------------
	// Load persistent state
	// --------------------------------------------------
	store, err := storage.NewStore("state.json")
	if err != nil {
		log.Fatalf("State store load failed: %v", err)
	}

	// --------------------------------------------------
	// Start browser
	// --------------------------------------------------
	br, err := browser.New(cfg.Browser.Headless)
	if err != nil {
		log.Fatalf("Browser start failed: %v", err)
	}
	defer br.Close()

	log.Println("Browser started")

	page := br.Rod.MustPage()

	// --------------------------------------------------
	// Authentication (session reuse → login fallback)
	// --------------------------------------------------
	log.Println("Attempting session reuse")

	if err := auth.LoadCookies(page, "cookies.json"); err == nil {
		page.MustNavigate("https://www.linkedin.com/feed")
		page.MustWaitLoad()
		log.Println("Session restored using cookies")
	} else {
		log.Println("No valid session found, performing login")

		if err := auth.Login(page); err != nil {
			log.Fatalf("Login failed: %v", err)
		}

		if err := auth.SaveCookies(page, "cookies.json"); err != nil {
			log.Fatalf("Failed to save cookies: %v", err)
		}

		log.Println("Login successful and cookies saved")
	}

	// --------------------------------------------------
	// Behavioral gates
	// --------------------------------------------------
	schedule := stealth.NewSchedule(10, 19)
	if err := schedule.Allow(); err != nil {
		log.Fatalf("Blocked by activity schedule: %v", err)
	}

	limiter := stealth.NewRateLimiter(40, 10)
	if err := limiter.Allow(); err != nil {
		log.Fatalf("Blocked by rate limiter: %v", err)
	}

	// --------------------------------------------------
	// SAFE DEMO ACTION (non-destructive)
	// --------------------------------------------------
	if store.Exists("demo_completed") {
		log.Println("Demo already completed earlier. Exiting safely.")
		return
	}

	stealth.ThinkPause()

	page.MustNavigate("https://www.w3schools.com/html/html_forms.asp")
	page.MustWaitLoad()

	if err := stealth.ScrollLikeHuman(page); err != nil {
		log.Fatalf("Scrolling failed: %v", err)
	}

	input, err := page.Timeout(10 * time.Second).Element("#fname")
	if err != nil {
		log.Fatalf("Input not found: %v", err)
	}

	stealth.ThinkPause()
	if err := stealth.MoveMouseLikeHuman(page, input); err != nil {
		log.Fatalf("Mouse movement failed: %v", err)
	}

	stealth.MicroPause()
	input.MustClick()

	stealth.MicroPause()
	if err := stealth.TypeLikeHuman(input, "Smit"); err != nil {
		log.Fatalf("Typing failed: %v", err)
	}

	// --------------------------------------------------
	// Persist state
	// --------------------------------------------------
	store.Set("demo_completed", true)
	_ = store.Save()

	log.Println("Demo action completed and state saved")

	// --------------------------------------------------
	// Debug visibility
	// --------------------------------------------------
	if os.Getenv("DEBUG") == "true" {
		time.Sleep(60 * time.Second)
	}
}
