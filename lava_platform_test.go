package main

import (
	"strings"
	"testing"

	"github.com/darellanodev/jetpack-game/objects"
	"github.com/hajimehoshi/ebiten/v2"
)

const lavaLayout = "test\n000000\n00L0-0\n0-0000\n000000\n000000\n313112"

func TestLavaPlatformLevel(t *testing.T) {
	if !isLevelValid(lavaLayout) || !isLevelValid(strings.ReplaceAll(lavaLayout, "\n", CRLF)) {
		t.Fatal("expected a dripping lava platform in the second platform row")
	}
	if isLevelValid(strings.Replace(lavaLayout, "313112", "31L112", 1)) {
		t.Fatal("the floor loader cannot handle a platform")
	}
	if isLevelValid(lavaLayout + "L") {
		t.Fatal("a stray platform marker after the floor must not reach the loader")
	}
}

func TestLavaPlatformCycle(t *testing.T) {
	p := lavaPlatform{x: 420, y: 272}
	for cycle := 0; cycle < 2; cycle++ {
		for tick := 0; tick < dripDelay; tick++ {
			if !p.drop().Empty() {
				t.Fatal("drop active during the warning or cooldown")
			}
			p.update()
		}
		start := p.drop()
		if start.Empty() || start.Min.Y < p.pool().Max.Y {
			t.Fatal("drop must appear below the platform")
		}
		for tick := 0; !p.drop().Empty(); tick++ {
			prev := p.drop()
			if tick > appHeight || prev.Max.Y > appHeight-floorHeight {
				t.Fatal("drop did not stop at the floor")
			}
			p.update()
			if next := p.drop(); !next.Empty() && (next.Min.X != prev.Min.X || next.Min.Y <= prev.Min.Y) {
				t.Fatal("expected a vertical fall")
			}
		}
	}
}

func TestLavaPlatformHazards(t *testing.T) {
	g := newOxygenTestGame(t)
	imgs := make([]*ebiten.Image, 7)
	imgs[0] = ebiten.NewImage(32, 64)
	g.player = objects.NewPlayer(imgs)
	g.platforms = []*objects.Platform{{}, {}}
	g.level = NewLevel()
	g.level.platformPlaces = [5]string{"000000", "00L0-0", "0-0000", "000000", "000000"}
	g.placeLevelPlatforms()
	for i, want := range [][2]int{{840, 272}, {210, 482}} {
		if x, y := g.platforms[i].Position(); [2]int{x, y} != want {
			t.Fatalf("pickup platform %d moved to %d,%d", i, x, y)
		}
	}

	hover := func(y, ticks int) {
		t.Helper()
		for i := 0; i < ticks; i++ {
			g.player.MoveTo(490, y)
			if err := g.Update(); err != nil {
				t.Fatal(err)
			}
		}
	}
	lives := g.player.Lives
	hover(450, 170)
	g.status = GameStatusPaused
	hover(450, 120)
	if g.player.Lives != lives {
		t.Fatal("hit before release or while paused")
	}
	g.status = GameStatusPlaying
	hover(450, 60)
	if g.player.Lives != lives-1 {
		t.Fatal("expected a falling drop after resuming")
	}
	hover(230, 1)
	if g.player.Lives != lives-1 {
		t.Fatal("pool bypassed respawn immunity")
	}
	g.player.InmuneToDamageTime = 0
	hover(230, 1)
	if g.player.Lives != lives-2 {
		t.Fatal("expected damage from the pool")
	}

	g.level.platformPlaces[1] = "0000-0"
	g.placeLevelPlatforms()
	g.player.InmuneToDamageTime = 0
	hover(230, 1)
	hover(450, 300)
	if g.player.Lives != lives-2 {
		t.Fatal("lava carried over to the next level")
	}
}
