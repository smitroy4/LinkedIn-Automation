package stealth

import (
	"math"
	"math/rand"
	"time"

	"github.com/go-rod/rod"
	"github.com/go-rod/rod/lib/proto"
)

// MoveMouseLikeHuman moves mouse to an element using Bézier curves
// Fully compatible with older Rod versions
func MoveMouseLikeHuman(page *rod.Page, el *rod.Element) error {
	// Get element bounding box via JS (Rod-version safe)
	result, err := el.Evaluate(&rod.EvalOptions{
		JS: `() => {
			const r = this.getBoundingClientRect();
			return { x: r.x, y: r.y, w: r.width, h: r.height };
		}`,
	})
	if err != nil {
		return err
	}

	box := result.Value.Map()

	targetX := box["x"].Num() + rand.Float64()*box["w"].Num()
	targetY := box["y"].Num() + rand.Float64()*box["h"].Num()

	// Random starting position
	startX := rand.Float64() * 120
	startY := rand.Float64() * 120

	// Bézier control points
	cp1X := startX + rand.Float64()*150
	cp1Y := startY + rand.Float64()*150
	cp2X := targetX - rand.Float64()*150
	cp2Y := targetY - rand.Float64()*150

	steps := rand.Intn(20) + 25 // 25–45 micro steps

	for i := 0; i <= steps; i++ {
		t := float64(i) / float64(steps)

		x := cubicBezier(startX, cp1X, cp2X, targetX, t)
		y := cubicBezier(startY, cp1Y, cp2Y, targetY, t)

		page.Mouse.MoveTo(proto.Point{
			X: x,
			Y: y,
		})

		time.Sleep(time.Duration(rand.Intn(15)+5) * time.Millisecond)
	}

	// Micro correction near target
	if rand.Float64() < 0.4 {
		page.Mouse.MoveTo(proto.Point{
			X: targetX + rand.Float64()*3,
			Y: targetY + rand.Float64()*3,
		})
		time.Sleep(time.Duration(rand.Intn(20)+10) * time.Millisecond)
	}

	return nil
}

// Cubic Bézier calculation
func cubicBezier(p0, p1, p2, p3, t float64) float64 {
	return math.Pow(1-t, 3)*p0 +
		3*math.Pow(1-t, 2)*t*p1 +
		3*(1-t)*math.Pow(t, 2)*p2 +
		math.Pow(t, 3)*p3
}
