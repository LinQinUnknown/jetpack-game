package objects

import (
	"testing"

	"github.com/hajimehoshi/ebiten/v2"
)

func TestEnemyAnimationUsesUpdates(t *testing.T) {
	sprites := []*ebiten.Image{
		ebiten.NewImage(128, 128),
		ebiten.NewImage(512, 128),
		ebiten.NewImage(512, 128),
	}
	enemy := NewEnemy(sprites)
	screen := ebiten.NewImage(1024, 768)
	for tick := 0; tick < 400; tick++ {
		if enemy.eyeTick != tick%eyeCycleTicks {
			t.Fatalf("eye tick after %d updates = %d", tick, enemy.eyeTick)
		}
		before := *enemy
		enemy.Draw(screen)
		enemy.Draw(screen)
		if *enemy != before {
			t.Fatalf("drawing changed enemy state at tick %d", tick)
		}
		enemy.Update()
	}
	enemy.Restart(240, 300)
	if x, y := enemy.Position(); x != 240 || y != 300 || enemy.eyeTick != 0 {
		t.Fatalf("restart at (%d, %d), eye tick %d", x, y, enemy.eyeTick)
	}
	enemy.Update()
	if x, y := enemy.Position(); x != 243 || y != 297 {
		t.Fatalf("first step after restart at (%d, %d)", x, y)
	}
}
