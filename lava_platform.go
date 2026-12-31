package main

import (
	"image"

	"github.com/darellanodev/jetpack-game/lib"
	"github.com/hajimehoshi/ebiten/v2"
)

// A floating pool is independent of the lava floors that launch drops upwards.
type lavaPlatform struct {
	x, y  int
	ticks int
}

const (
	dripDelay          = 3 * ebiten.DefaultTPS
	dripWarning        = 3 * ebiten.DefaultTPS / 4
	dripSize           = 32
	lavaPlatformWidth  = 166
	lavaPlatformHeight = 16
	rimWidth           = 15
)

func (p *lavaPlatform) pool() image.Rectangle {
	return image.Rect(p.x+rimWidth, p.y-12, p.x+lavaPlatformWidth-rimWidth, p.y+4)
}

func (p *lavaPlatform) drop() image.Rectangle {
	if p.ticks < dripDelay {
		return image.Rectangle{}
	}
	x := p.x + (lavaPlatformWidth-dripSize)/2
	y := p.y + lavaPlatformHeight + (p.ticks-dripDelay)*6
	return image.Rect(x, y, x+dripSize, y+dripSize)
}

func (p *lavaPlatform) update() {
	p.ticks++
	if p.drop().Max.Y > appHeight-floorHeight {
		p.ticks = 0
	}
}

func (p *lavaPlatform) hits(player GameObject) bool {
	hitbox := player.CollisionHitBox()
	if hitbox == nil {
		return false
	}
	x, y := player.Position()
	bounds := hitbox.Bounds()
	box := image.Rect(x, y, x+bounds.Dx(), y+bounds.Dy())
	return box.Overlaps(p.pool()) || box.Overlaps(p.drop())
}

func (p *lavaPlatform) draw(screen *ebiten.Image, count int) {
	pool := p.pool()
	// Raise the ends of the existing platform sprite to contain the pool.
	deck := sprites["platform"]
	for _, x := range []int{0, lavaPlatformWidth - rimWidth} {
		rim := deck.SubImage(image.Rect(x, 0, x+rimWidth, lavaPlatformHeight)).(*ebiten.Image)
		lib.DrawNormalScaledImage(screen, rim, p.x+x, p.y-lavaPlatformHeight, 1, 1.5)
	}
	lib.DrawNormalImage(screen, deck, p.x, p.y)
	frame := (count / 5 % 4) * floorWidth
	surface := sprites["lava_floor"].SubImage(image.Rect(frame, 0, frame+pool.Dx(), pool.Dy())).(*ebiten.Image)
	// Pulse the lake before a drop breaks away.
	if left := dripDelay - p.ticks; left > 0 && left <= dripWarning && left%15 < 8 {
		lib.DrawLightenImage(screen, surface, pool.Min.X, pool.Min.Y, 0.3)
	} else {
		lib.DrawNormalImage(screen, surface, pool.Min.X, pool.Min.Y)
	}
	if drop := p.drop(); !drop.Empty() {
		lib.DrawNormalImage(screen, sprites["lava_drop"], drop.Min.X, drop.Min.Y)
	}
}
