package main

import (
	"testing"

	"github.com/darellanodev/jetpack-game/objects"
	"github.com/hajimehoshi/ebiten/v2"
)

func TestResetGameRestartsRocketLandingAndImmunity(t *testing.T) {
	g := lifeTestGame(t)
	g.rocket = objects.NewRocket(make([]*ebiten.Image, 4))
	g.rocket.MoveTo(objects.StartRocketX, g.rocket.LandedY)
	g.player.InmuneToDamageTime = 200
	g.status = GameStatusResetGame

	if err := g.Update(); err != nil {
		t.Fatal(err)
	}
	if g.player.InmuneToDamageTime != 0 {
		t.Fatalf("reset kept damage immunity: %d", g.player.InmuneToDamageTime)
	}
	if g.status != GameStatusLanding {
		t.Fatalf("expected the landing animation after reset, got status %d", g.status)
	}
	if y := g.rocket.GetY(); y <= objects.StartRocketY || y >= g.rocket.LandedY {
		t.Fatalf("rocket did not restart its landing from the top: y=%d", y)
	}
}
