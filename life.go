package main

import (
	"math/rand"

	"github.com/darellanodev/jetpack-game/lib"
	"github.com/darellanodev/jetpack-game/objects"
	"github.com/hajimehoshi/ebiten/v2"
)

type lifeDrop struct {
	icon             *ebiten.Image
	x, y, landingY   int
	delay, remaining int
}

func newLifeDrop(icon *ebiten.Image, platforms []*objects.Platform) lifeDrop {
	x, y := platforms[rand.Intn(len(platforms))].Position()
	return lifeDrop{
		icon:      icon,
		x:         x + (platformWidthLanding-icon.Bounds().Dx())/2,
		landingY:  y - icon.Bounds().Dy(),
		delay:     (5 + rand.Intn(11)) * ebiten.DefaultTPS,
		remaining: 6 * ebiten.DefaultTPS,
	}
}

func (d *lifeDrop) Position() (int, int) { return d.x, d.y }

func (d *lifeDrop) CollisionHitBox() *ebiten.Image { return d.icon }

func (d *lifeDrop) active() bool { return d.delay == 0 && d.remaining > 0 }

func (d *lifeDrop) update(fuel *objects.Fuel) {
	if d.delay > 0 {
		d.delay--
		if d.delay == 0 && !fuel.Snaps {
			// Pick the side of the platform away from the current fuel drop.
			if x, _ := fuel.Position(); x < d.x {
				d.x += d.icon.Bounds().Dx()
			} else {
				d.x -= d.icon.Bounds().Dx()
			}
		}
		return
	}
	if d.remaining == 0 {
		return
	}
	if d.y < d.landingY {
		d.y += objects.FallingFuelVelocity
		if d.y > d.landingY {
			d.y = d.landingY
		}
	} else {
		d.remaining--
	}
}

func (d *lifeDrop) draw(screen *ebiten.Image, count int) {
	if !d.active() {
		return
	}
	if d.y < d.landingY {
		canopy := sprites["parachute"]
		x := d.x + (d.icon.Bounds().Dx()-canopy.Bounds().Dx())/2
		lib.DrawNormalImage(screen, canopy, x, d.y-canopy.Bounds().Dy())
	}
	op := &ebiten.DrawImageOptions{}
	op.GeoM.Translate(float64(d.x), float64(d.y))
	if count/15%2 != 0 {
		op.ColorScale.ScaleAlpha(0.35)
	}
	screen.DrawImage(d.icon, op)
}
