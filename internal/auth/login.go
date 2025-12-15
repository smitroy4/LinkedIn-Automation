package auth

import (
	"errors"
	"os"
	"strings"
	"time"

	"github.com/go-rod/rod"
)

// Login performs LinkedIn login or reuses session
func Login(page *rod.Page) error {
	email := os.Getenv("LINKEDIN_EMAIL")
	password := os.Getenv("LINKEDIN_PASSWORD")

	if email == "" || password == "" {
		return errors.New("missing LinkedIn credentials in environment")
	}

	page.MustNavigate("https://www.linkedin.com/login")
	page.MustWaitLoad()

	page.MustElement("#username").MustInput(email)
	page.MustElement("#password").MustInput(password)

	page.MustElement(`button[type="submit"]`).MustClick()

	// Give LinkedIn time to react
	time.Sleep(5 * time.Second)

	url := page.MustInfo().URL

	// Check for checkpoints
	if strings.Contains(url, "checkpoint") {
		return errors.New("security checkpoint detected (2FA/captcha)")
	}

	// Check login success
	if !strings.Contains(url, "/feed") {
		return errors.New("login failed or blocked")
	}

	return nil
}
