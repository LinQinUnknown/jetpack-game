package objects

import (
	_ "image/png"

	"github.com/darellanodev/jetpack-game/lib"
	"github.com/hajimehoshi/ebiten/v2"
)

const (
	EnemyStartX   = 187
	EnemyStartY   = 500
	EnemySize     = 128
	eyeWaitTicks  = 200
	eyeFrameTicks = 20
	eyeStripTicks = frameCount * eyeFrameTicks
	eyeCycleTicks = eyeWaitTicks + 2*eyeStripTicks

	enemySpeed    = 3
	enemyMaxRight = 970
	enemyMaxLeft  = 60
	enemyMaxUp    = 170
	enemyMaxDown  = 670
)

type Enemy struct {
	x, y                  int
	up, down, left, right bool
	eyeTick               int
	img                   *ebiten.Image
	imgAnimClosingEyes    *ebiten.Image
	imgAnimOpeningEyes    *ebiten.Image
}

func NewEnemy(enemySprites []*ebiten.Image) *Enemy {
	e := &Enemy{
		img:                enemySprites[0],
		imgAnimClosingEyes: enemySprites[1],
		imgAnimOpeningEyes: enemySprites[2],
	}
	e.Restart(EnemyStartX, EnemyStartY)
	return e
}

// Restart starts a level with the same direction and open eyes every time.
func (e *Enemy) Restart(x, y int) {
	e.x, e.y = x, y
	e.up, e.down = true, false
	e.right, e.left = true, false
	e.eyeTick = 0
}

func (e *Enemy) CollisionHitBox() *ebiten.Image {
	return e.img
}

func (e *Enemy) Position() (int, int) {
	return e.x, e.y
}

func (e *Enemy) Draw(screen *ebiten.Image) {
	lib.DrawNormalImage(screen, e.img, e.x, e.y)
	tick := e.eyeTick - eyeWaitTicks
	if tick < 0 {
		return
	}
	strip := e.imgAnimClosingEyes
	if tick >= eyeStripTicks {
		strip = e.imgAnimOpeningEyes
		tick -= eyeStripTicks
	}
	eyes := lib.GetSubImage(strip, EnemySize, EnemySize, tick, frameCount, eyeFrameTicks)
	lib.DrawNormalImage(screen, eyes, e.x, e.y)
}

func (e *Enemy) Update() {
	e.eyeTick = (e.eyeTick + 1) % eyeCycleTicks

	enemyCenterX := e.x + (EnemySize / 2)
	enemyCenterY := e.y + (EnemySize / 2)

	if e.right {
		e.x += enemySpeed
	}
	if e.left {
		e.x -= enemySpeed
	}
	if e.up {
		e.y -= enemySpeed
	}
	if e.down {
		e.y += enemySpeed
	}

	if enemyCenterX > enemyMaxRight {
		e.left = true
		e.right = false
	}
	if enemyCenterX < enemyMaxLeft {
		e.right = true
		e.left = false
	}
	if enemyCenterY < enemyMaxUp {
		e.down = true
		e.up = false
	}
	if enemyCenterY > enemyMaxDown {
		e.up = true
		e.down = false
	}

}
