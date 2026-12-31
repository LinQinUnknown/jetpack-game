package main

import (
	"testing"

	"github.com/darellanodev/jetpack-game/hud"
	"github.com/darellanodev/jetpack-game/objects"
	"github.com/darellanodev/jetpack-game/particles"
	"github.com/hajimehoshi/ebiten/v2"
)

func newOxygenTestGame(t *testing.T) *Game {
	t.Helper()
	previousSound := soundEnabled
	soundEnabled = false
	t.Cleanup(func() { soundEnabled = previousSound })

	// No hit boxes, so only the oxygen timer can cost a life.
	return &Game{
		status:     GameStatusPlaying,
		player:     &objects.Player{Lives: 2},
		blackfader: &objects.Blackfader{},
		enemy:      &objects.Enemy{},
		fuel:       &objects.Fuel{},
		rocket:     &objects.Rocket{},
		platforms:  []*objects.Platform{{}},
		hud:        hud.NewHud(make([]*ebiten.Image, 2)),
		smoke:      particles.NewSmoke(nil),
		explosion:  particles.NewExplosion(nil),
	}
}

func TestOxygenDepletion(t *testing.T) {
	g := newOxygenTestGame(t)
	step := func() {
		t.Helper()
		if err := g.Update(); err != nil {
			t.Fatal(err)
		}
	}

	// The HUD drains one percent every 121 updates.
	for life := 2; life > 0; life-- {
		for i := 0; i < 100*121-1; i++ {
			step()
		}
		if g.player.Lives != life {
			t.Fatal("lost a life before the full tank ran out")
		}
		g.status = GameStatusPaused
		step()
		if g.player.Lives != life || g.status != GameStatusPaused {
			t.Fatal("lost a life while paused")
		}
		g.status = GameStatusPlaying
		step()
		if g.player.Lives != life-1 || !g.explosion.Creating || g.player.InmuneToDamageTime == 0 {
			t.Fatalf("expected one death at zero oxygen, got %d lives", g.player.Lives)
		}
		if life > 1 && g.status != GameStatusPlaying {
			t.Fatal("expected to respawn with one life left")
		}
	}
	if g.status != GameStatusGameOver {
		t.Fatal("running out of oxygen on the last life should end the game")
	}
	if !g.hud.OutOfOxygen() {
		t.Fatal("the final death should leave the tank empty")
	}
}

func TestRespawnJustBeforeOxygenRunsOut(t *testing.T) {
	g := newOxygenTestGame(t)
	for i := 0; i < 100*121-1; i++ {
		g.hud.Update()
	}
	g.loseLife() // A collision one tick before the tank would run out.
	if err := g.Update(); err != nil {
		t.Fatal(err)
	}
	if g.player.Lives != 1 || g.status != GameStatusPlaying {
		t.Fatal("a near-empty tank took a second life immediately after respawn")
	}
}
