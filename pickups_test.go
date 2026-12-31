package main

import (
	"testing"

	"github.com/darellanodev/jetpack-game/objects"
	"github.com/hajimehoshi/ebiten/v2"
)

func TestFuelAfterHeart(t *testing.T) {
	g := lifeTestGame(t)
	g.fuel = objects.NewFuel(ebiten.NewImage(32, 32), nil)
	px, _ := g.platforms[0].Position()
	g.life.delay = 0
	for _, dx := range []int{0, 59, 134} {
		g.life.x = px + dx
		g.life.y = g.life.landingY
		heart := g.life
		for i := 0; i < 100; i++ {
			g.restartLevel()
			if g.life != heart {
				t.Fatal("respawn moved the heart")
			}
			x, _ := g.fuel.Position()
			if x < px || x >= px+platformWidthLanding || (x > g.life.x-64 && x < g.life.x+64) {
				t.Fatalf("fuel at %d, heart at %d: need room for the 32px player between pickups", x, g.life.x)
			}
		}
	}
}

func TestHeartAfterFuel(t *testing.T) {
	g := lifeTestGame(t)
	px, _ := g.platforms[0].Position()
	for dx := 0; dx < platformWidthLanding; dx++ {
		g.fuel.MoveTo(px+dx, 100)
		d := newLifeDrop(sprites["heart"], g.platforms)
		d.delay = 1
		d.update(g.fuel)
		if d.x < px || d.x >= px+platformWidthLanding || (d.x > px+dx-64 && d.x < px+dx+64) {
			t.Fatalf("heart at %d too close to fuel at %d", d.x, px+dx)
		}
	}
}

func TestTopRowPickups(t *testing.T) {
	g := lifeTestGame(t)
	g.loseLife()
	g.fuel = objects.NewFuel(ebiten.NewImage(32, 32), nil)
	g.level.platformPlaces = [5]string{"0-0000", "000000", "000000", "000000", "000000"}
	g.placeLevelPlatforms()
	g.life = newLifeDrop(sprites["heart"], g.platforms)
	g.life.delay = 1
	g.restartFuel()
	for i := 0; i < 100; i++ {
		g.fuel.Update()
		g.life.update(g.fuel)
	}
	fx, fy := g.fuel.Position()
	if g.life.y < 135 || fy < 135 {
		t.Fatalf("pickups behind HUD: heart y=%d, fuel y=%d", g.life.y, fy)
	}
	g.player.MoveTo(g.life.x, 135)
	if err := g.Update(); err != nil {
		t.Fatal(err)
	}
	if g.player.Lives != 3 || g.player.HasFuel {
		t.Fatal("expected to collect only the heart")
	}
	g.player.MoveTo(fx, 135)
	if err := g.Update(); err != nil {
		t.Fatal(err)
	}
	if !g.player.HasFuel || g.player.Lives != 3 {
		t.Fatal("expected to collect the fuel separately")
	}

	g.level.platformPlaces = [5]string{"000000", "0-0000", "000000", "000000", "000000"}
	g.placeLevelPlatforms()
	if _, y := g.platforms[0].Position(); y != 272 {
		t.Fatalf("second row moved to y=%d, want 272", y)
	}
}
