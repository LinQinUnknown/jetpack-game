package main

import (
	"strings"
	"testing"

	"github.com/darellanodev/jetpack-game/objects"
)

func TestFloorRowOnlyAcceptsFloorTiles(t *testing.T) {
	const rows = "test\n000000\n-0L000\n000000\n000000\n000000\n"
	for _, floor := range []string{"111111", "123321"} {
		if !isLevelValid(rows + floor) {
			t.Errorf("rejected valid floor %q", floor)
		}
	}
	for _, floor := range []string{"011111", "112-31", "11111L", "11111", "1111111"} {
		if isLevelValid(rows + floor) {
			t.Errorf("accepted invalid floor %q", floor)
		}
	}
}

func TestPlatformCountFollowsLevel(t *testing.T) {
	g := &Game{level: NewLevel(), platforms: []*objects.Platform{{}, {}}}
	for _, row := range []string{"-00000", "000000", "-L--00", "------", "00-000"} {
		g.level.platformPlaces[1] = row
		g.placeLevelPlatforms()
		if len(g.platforms) != strings.Count(row, "-") || len(g.lavaPlatforms) != strings.Count(row, "L") {
			t.Fatalf("%q: got %d regular and %d lava platforms", row, len(g.platforms), len(g.lavaPlatforms))
		}
	}
}

func TestManyPlatformsAcrossRows(t *testing.T) {
	g := &Game{level: NewLevel(), platforms: []*objects.Platform{{}, {}}}
	g.level.platformPlaces = [5]string{"000000", "-L-000", "0-0-00", "000000", "000000"}
	g.placeLevelPlatforms()
	if len(g.platforms) != 4 {
		t.Fatalf("got %d platforms, want 4", len(g.platforms))
	}
	for i, want := range [][2]int{{0, 272}, {420, 272}, {210, 482}, {630, 482}} {
		if x, y := g.platforms[i].Position(); [2]int{x, y} != want {
			t.Errorf("platform %d at %d,%d, want %v", i, x, y, want)
		}
	}
}

func TestOffscreenCellsAreNotPickupTargets(t *testing.T) {
	g := &Game{level: NewLevel()}
	g.level.platformPlaces = [5]string{"00000-", "000000", "0-0000", "000000", "-00000"}
	g.placeLevelPlatforms()
	if len(g.platforms) != 3 {
		t.Fatal("expected all three regular platforms to be loaded")
	}
	if x, y := pickupLanding(g.platforms); x != 210 || y != 482 {
		t.Fatalf("pickup target %d,%d, want the only visible platform", x, y)
	}
}

func TestPickupsWithoutRegularPlatforms(t *testing.T) {
	g := lifeTestGame(t)
	levels[1] = "test\n000000\n00L000\n000000\n000000\n000000\n111111"
	g.status = GameStatusInit
	if err := g.Update(); err != nil {
		t.Fatal(err)
	}
	if len(g.platforms) != 0 || len(g.lavaPlatforms) != 1 {
		t.Fatal("platforms from the first level leaked into the next")
	}
	g.life.delay = 1
	for i := 0; i < appHeight; i++ {
		g.fuel.Update()
		g.life.update(g.fuel)
	}
	x, y := g.fuel.Position()
	if x < 0 || x >= appWidth || y < 135 || y >= appHeight || g.life.y != g.life.landingY || g.life.y < 135 || g.life.y >= appHeight {
		t.Fatalf("unreachable fuel at %d,%d or heart at y=%d", x, y, g.life.landingY)
	}
}
