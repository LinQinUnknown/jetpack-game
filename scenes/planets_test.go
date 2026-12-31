package scenes

import (
	"strings"
	"testing"

	"github.com/darellanodev/jetpack-game/hud"
	"github.com/darellanodev/jetpack-game/objects"
)

func TestPlanetTypingSound(t *testing.T) {
	p := &Planets{rocket: &objects.Rocket{}, typeWriter: hud.NewTypeWriter()}

	// Start at the reveal height so even the longest random delays fit.
	p.y = 100 - initialFirePlanetY
	for p.IsTraveling() {
		before := p.approachText
		click := p.Update()
		added := strings.TrimPrefix(p.approachText, before)
		if want := added != "" && added != " "; click != want {
			t.Fatalf("added %q after %q: click = %v, want %v", added, before, click, want)
		}
	}
	if p.approachText != "Approaching the fire planet" {
		t.Fatalf("incomplete message: %q", p.approachText)
	}
}

func TestSkipStopsPlanetTyping(t *testing.T) {
	p := &Planets{rocket: &objects.Rocket{}, typeWriter: hud.NewTypeWriter(), y: 201}
	p.Skip()
	for i := 0; i < 20; i++ {
		if p.Update() || p.approachText != "" {
			t.Fatal("typewriter continued after skipping")
		}
	}
}
