package main

import (
	"testing"

	"github.com/darellanodev/jetpack-game/objects"
	"github.com/hajimehoshi/ebiten/v2"
)

func lifeTestGame(t *testing.T) *Game {
	t.Helper()
	g := newOxygenTestGame(t)
	images := make([]*ebiten.Image, 7)
	images[0] = ebiten.NewImage(32, 64)
	g.player = objects.NewPlayer(images)
	previousSprites, previousLevels := sprites, levels
	t.Cleanup(func() { sprites, levels = previousSprites, previousLevels })
	sprites = map[string]*ebiten.Image{"heart": ebiten.NewImage(32, 32)}
	const level = "test\r\n000000\r\n000000\r\n0-0000\r\n000000\r\n000000\r\n111111"
	levels = []string{level, level}
	g.level = NewLevel()
	for i := 0; i < 6; i++ {
		g.floors = append(g.floors, objects.NewFloor(make([]*ebiten.Image, 4)))
	}
	g.status = GameStatusInit
	if err := g.Update(); err != nil {
		t.Fatal(err)
	}
	return g
}

func TestLifeDropWaitsForMissingLife(t *testing.T) {
	g := lifeTestGame(t)
	delay := g.life.delay
	if g.player.Lives != 3 || delay < 5*ebiten.DefaultTPS || delay > 15*ebiten.DefaultTPS {
		t.Fatalf("unexpected start: %d lives, delay %d", g.player.Lives, delay)
	}
	for i := 0; i <= delay; i++ {
		if err := g.Update(); err != nil {
			t.Fatal(err)
		}
		if g.life.active() || g.life.delay != delay {
			t.Fatal("the drop timer ran at full lives")
		}
	}

	g.loseLife()
	for i := 1; i <= delay; i++ {
		if err := g.Update(); err != nil {
			t.Fatal(err)
		}
		if g.life.active() != (i == delay) {
			t.Fatalf("unexpected drop state %d ticks after damage, delay %d", i, delay)
		}
	}
	falling := g.life
	g.loseLife()
	if g.life != falling {
		t.Fatal("further damage replaced the falling heart")
	}
}

func TestLifeDropFallsOnceAndExpires(t *testing.T) {
	g := lifeTestGame(t)
	g.loseLife()
	step := func(n int) {
		t.Helper()
		for i := 0; i < n; i++ {
			if err := g.Update(); err != nil {
				t.Fatal(err)
			}
		}
	}
	if g.life.active() || g.life.delay <= 0 {
		t.Fatal("unexpected drop at level start")
	}
	g.fuel.MoveTo(g.life.x, 482-29)
	step(g.life.delay)
	if !g.life.active() {
		t.Fatal("missing drop")
	}
	start := g.life.y
	step(1)
	if g.life.y <= start {
		t.Fatal("heart did not descend")
	}

	g.status = GameStatusPaused
	paused := g.life
	step(60)
	if g.life != paused {
		t.Fatal("pause moved the drop or changed its timer")
	}
	g.status = GameStatusPlaying
	step(250)
	if !g.life.active() || g.life.y != 482-32 {
		t.Fatalf("expected a heart on the platform, got %+v", g.life)
	}
	if x, _ := g.fuel.Position(); g.life.x+32 > x && g.life.x < x+32 {
		t.Fatal("heart obscures the fuel")
	}
	step(g.life.remaining)
	if g.life.active() {
		t.Fatal("heart did not expire")
	}
	g.loseLife()
	step(15 * ebiten.DefaultTPS)
	if g.life.delay != 0 || g.life.remaining != 0 || g.player.Lives != 1 {
		t.Fatal("expired drop returned after respawning")
	}
	g.status = GameStatusInit
	step(1)
	if g.level.number != 2 || g.life.delay <= 0 || g.life.remaining == 0 {
		t.Fatal("next level did not schedule a fresh drop")
	}
}

func TestLifeDropCollectsOnceWithoutUsingFuel(t *testing.T) {
	g := lifeTestGame(t)
	g.loseLife()
	g.life.delay = 0
	g.life.y = 300
	g.player.MoveTo(g.life.x, g.life.y)
	g.fuel.Snaps = true
	g.player.HasFuel = true
	for i := 0; i < 2; i++ {
		if err := g.Update(); err != nil {
			t.Fatal(err)
		}
	}
	if g.player.Lives != 3 || g.life.active() || !g.player.HasFuel || !g.fuel.Snaps {
		t.Fatalf("got %d lives, drop active %v, carrying fuel %v", g.player.Lives, g.life.active(), g.player.HasFuel)
	}
	g.loseLife()
	for i := 0; i < 15*ebiten.DefaultTPS; i++ {
		if err := g.Update(); err != nil {
			t.Fatal(err)
		}
	}
	if g.life.delay != 0 || g.life.remaining != 0 || g.player.Lives != 2 {
		t.Fatal("damage rearmed a collected drop")
	}
}
