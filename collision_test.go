package main

import (
	"testing"

	"github.com/darellanodev/jetpack-game/objects"
	"github.com/hajimehoshi/ebiten/v2"
)

func TestSpriteContact(t *testing.T) {
	player := objects.NewPlayer([]*ebiten.Image{ebiten.NewImage(32, 64), nil, nil, nil, nil, nil, nil})
	// The standing astronaut covers [2,28) x [2,62) within its frame.
	// At each edge, only transparent padding overlaps. Step one pixel inward.
	edge := func(name string, hit func(GameObject) bool, x, y, dx, dy int) {
		t.Helper()
		player.MoveTo(x, y)
		if hit(player) {
			t.Errorf("%s: transparent padding hit at (%d,%d)", name, x, y)
		}
		player.MoveTo(x+dx, y+dy)
		if !hit(player) {
			t.Errorf("%s: missed one pixel of overlap at (%d,%d)", name, x+dx, y+dy)
		}
	}

	enemy := objects.NewEnemy([]*ebiten.Image{ebiten.NewImage(128, 128), nil, nil})
	ex, ey := enemy.Position()
	hitsEnemy := func(p GameObject) bool { return checkCollision(p, enemy) }
	edge("enemy left", hitsEnemy, ex+10-28, ey+32, 1, 0)
	edge("enemy right", hitsEnemy, ex+118-2, ey+32, -1, 0)
	edge("enemy top", hitsEnemy, ex+48, ey+16-62, 0, 1)
	edge("enemy bottom", hitsEnemy, ex+48, ey+116-2, 0, -1)

	platform := lavaPlatform{x: 420, y: 272, ticks: dripDelay + 20}
	pos := platform.drop().Min
	drop := objects.NewLavadrop(ebiten.NewImage(32, 32))
	drop.SetInitialPosition(pos.X, pos.Y)
	hitsDrop := func(p GameObject) bool { return checkCollision(p, drop) }
	for name, hit := range map[string]func(GameObject) bool{"vent": hitsDrop, "drip": platform.hits} {
		edge(name+" left", hit, pos.X+3-28, pos.Y, 1, 0)
		edge(name+" right", hit, pos.X+26-2, pos.Y, -1, 0)
		edge(name+" top", hit, pos.X, pos.Y+3-62, 0, 1)
		edge(name+" bottom", hit, pos.X, pos.Y+30-2, 0, -1)
	}

	edge("pool", platform.hits, platform.pool().Min.X-28, platform.y-32, 1, 0)
	floor := objects.NewFloor([]*ebiten.Image{ebiten.NewImage(floorWidth, floorHeight), nil, nil, nil})
	floor.MoveTo(0, appHeight-floorHeight)
	player.Restart(50)
	if !checkCollision(player, floor) {
		t.Error("standing player's boots must still touch the floor")
	}
}
