package hud

import (
	"image/color"
	_ "image/png"
	"math"

	"github.com/darellanodev/jetpack-game/lib"
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/text"
)

type Hud struct {
	x					int
	y					int
	oxygen				int
	oxygenTimeToConsume int
	oxygenPulseTick     int
	levelTitle			string
	lives				int
	img 				*ebiten.Image	
	liveImg				*ebiten.Image	
	oxygenBar			*Progressbar
}

func NewHud(hudSprites []*ebiten.Image) *Hud {
	
	return &Hud{
		x: 0,
		y: 0,
		oxygen: maxOxygenCapacity,
		oxygenTimeToConsume: maxOxygenTimeToConsume,
		img: hudSprites[0],
		liveImg: hudSprites[1],
		oxygenBar: NewProgressbar(375, 33, 620, 33, 100, 120, false),
	}
}

const (
	maxOxygenCapacity      = 610
	maxOxygenTimeToConsume = 10
	lowOxygenThreshold     = 50
)

func (h *Hud) SetMaxOxygenCapacity() {
	h.oxygen = maxOxygenCapacity
	h.oxygenBar.percentage = maxPercentage
	h.oxygenBar.delayTime = 0
	h.updateOxygenWarning()
}

func (h *Hud) OutOfOxygen() bool {
	return h.oxygenBar.IsEmpty()
}

func (h *Hud) SetTitle(levelTitle string) {
	h.levelTitle = levelTitle
}

func (h *Hud) SetLives(lives int) {
	h.lives = lives
}

func (h *Hud) Update() {

	if h.oxygenBar.IsNotEmpty() {
		h.oxygenBar.UpdateDecrease()
	}
	h.updateOxygenWarning()
}

func (h *Hud) updateOxygenWarning() {
	if h.oxygenBar.percentage >= lowOxygenThreshold {
		h.oxygenPulseTick = 0
		h.oxygenBar.background = defaultBarBackground
		return
	}

	// Pulse once per second, independently of the oxygen drain timer.
	h.oxygenPulseTick = (h.oxygenPulseTick + 1) % ebiten.DefaultTPS
	phase := 2 * math.Pi * float64(h.oxygenPulseTick) / ebiten.DefaultTPS
	strength := (1 - math.Cos(phase)) / 2
	blend := func(from, to uint8) uint8 {
		return uint8(float64(from)*(1-strength) + float64(to)*strength + 0.5)
	}
	base := defaultBarBackground
	h.oxygenBar.background = color.RGBA{
		R: blend(base.R, 0xc0),
		G: blend(base.G, 0x24),
		B: blend(base.B, 0x28),
		A: blend(base.A, 0xf0),
	}
}

func (h *Hud) drawTitle(screen *ebiten.Image) {
	text.Draw(screen, "Level " + h.levelTitle, lib.MplusSmallFont, 105, 115, color.Black)
}

func (h *Hud) Draw(screen *ebiten.Image) {

	h.drawBackground(screen)
	h.drawOxigenBar(screen)
	h.drawTitle(screen)
	h.drawLives(screen)
}

func (h *Hud) drawLive(offset int, screen *ebiten.Image) {
	
	lib.DrawNormalImage(screen, h.liveImg, h.x + 80 + offset, h.y + 27)

}

func (h *Hud) drawLives(screen *ebiten.Image) {

	for i := 0; i < h.lives; i++ {
		h.drawLive(0 + (i * 30), screen)
	}

}

func (h *Hud) drawBackground(screen *ebiten.Image) {

	lib.DrawNormalImage(screen, h.img, h.x, h.y)
	
}

func (h *Hud) drawOxigenBar(screen *ebiten.Image) {
	h.oxygenBar.Draw(screen)
	// vector.DrawFilledRect(screen, 375, 33, float32(h.oxygen), 18, color.RGBA{0xff, 0xff, 0xff, 0xff}, true)
}

func (h *Hud) MoveTo(x, y int) {
	h.x = x
	h.y = y
}
