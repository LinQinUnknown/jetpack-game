package main

import (
	"embed"
	"image"

	"github.com/darellanodev/jetpack-game/objects"
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/ebitenutil"
)

var (

	sprites map[string] *ebiten.Image

	playerFilenameSprites = []string{
		"player_walk_right_with_fuel",
		"player_walk_right",
		"player_right_with_fuel",
		"player_right",
		"player_center",
		"fire_right",
		"fire_center",
	}

	hudFilenameSprites = []string{
		"hud",
		"heart",
		"cloud",
		"live",
		"circle_planet_selector",
	}
	
	rocketFilenameSprites = []string{
		"rocket",
		"rocket_fuel_indicator_off",
		"rocket_fuel_indicator_on",
	}
	
	backgroundsFilenameSprites = []string{
		"background1",
		"background2",
		"blinking_star",
		"mainmenu",
	}
	
	floorsFilenameSprites = []string{
		"vulcan_floor",
		"lava_floor",
	}
	
	enemiesFilenameSprites = []string{
		"enemy1",
		"enemy1_closing_eyes",
		"enemy1_opening_eyes",
		"lava_drop",
	}

	planetFilenameSprites = []string{
		"fire_planet",
		"green_planet",
		"starfield1",
		"starfield2",
	}
	
	othersFilenameSprites = []string{
		"fuel",
		"platform",
		"parachute",
		"pillar",
	}
	
	particlesFilenameSprites = []string{
		"smoke",
		"explosion",
		"fire",
	}

	treesSprites = []string{
		"fire_tree_01",
		"fire_tree_02",
		"fire_tree_03",
		"fire_tree_04",
		"fire_tree_05",
	}
)

func loadImage(filesystem embed.FS, file string) (*ebiten.Image, error) {
	var err error

	// Preload images
	img, _, err := ebitenutil.NewImageFromFileSystem(assets,file)
	if err != nil {
		return nil, err
	}
	return ebiten.NewImageFromImage(img), nil
}

func LoadFolderSprites(directory string, spriteNames []string) error {
	var err error

	for _, spriteName := range spriteNames{
		path := "assets/img/" + directory + spriteName + ".png"
		sprites[spriteName], err = loadImage(assets, path)
		if err != nil {
			return err
		}
	}

	return nil

}

func LoadSprites() error{

	sprites = make(map[string]*ebiten.Image)

	if err := LoadFolderSprites("player/", playerFilenameSprites); err != nil {
		return err
	}
	if err := LoadFolderSprites("hud/", hudFilenameSprites); err != nil {
		return err
	}
	if err := LoadFolderSprites("rocket/", rocketFilenameSprites); err != nil {
		return err
	}
	if err := LoadFolderSprites("backgrounds/", backgroundsFilenameSprites); err != nil {
		return err
	}
	if err := LoadFolderSprites("floors/", floorsFilenameSprites); err != nil {
		return err
	}
	if err := LoadFolderSprites("enemies/", enemiesFilenameSprites); err != nil {
		return err
	}
	if err := LoadFolderSprites("others/", othersFilenameSprites); err != nil {
		return err
	}
	if err := LoadFolderSprites("particles/", particlesFilenameSprites); err != nil {
		return err
	}
	if err := LoadFolderSprites("planets/", planetFilenameSprites); err != nil {
		return err
	}
	if err := LoadFolderSprites("trees/", treesSprites); err != nil {
		return err
	}
	
	return nil
}

type GameObject interface {
	CollisionHitBox() *ebiten.Image
	Position() (int, int)
}

func checkCollision(a, b GameObject) bool {
	return collisionBounds(a).Overlaps(collisionBounds(b))
}

// Trim the transparent margins measured in the PNGs. Use the standing
// astronaut's box throughout the walk cycle so movement doesn't change it.
func collisionBounds(obj GameObject) image.Rectangle {
	sprite := obj.CollisionHitBox()
	if sprite == nil {
		return image.Rectangle{}
	}
	box := image.Rectangle{Max: sprite.Bounds().Size()}
	switch obj.(type) {
	case *objects.Player:
		box = box.Intersect(image.Rect(2, 2, 28, 62))
	case *objects.Enemy:
		box = box.Intersect(image.Rect(10, 16, 118, 116))
	case *objects.Lavadrop:
		box = lavaDropBounds(box)
	}
	x, y := obj.Position()
	return box.Add(image.Pt(x, y))
}

// Both floor vents and dripping platforms draw the same lava_drop sprite.
func lavaDropBounds(frame image.Rectangle) image.Rectangle {
	return frame.Intersect(image.Rect(3, 3, 26, 30).Add(frame.Min))
}
