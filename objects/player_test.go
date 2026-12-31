package objects

import "testing"

func TestRestartResetsPlayerMotion(t *testing.T) {
	p := &Player{
		vx:       4.5,
		vy:       -3,
		engineOn: true,
		HasFuel:  true,
	}

	p.Restart(120)

	if p.x != 120 || p.y != groundY-playerOffsetY {
		t.Fatalf("unexpected restart position: (%d, %d)", p.x, p.y)
	}
	if p.vx != 0 || p.vy != 0 {
		t.Fatalf("restart kept velocity: vx=%v vy=%v", p.vx, p.vy)
	}
	if p.engineOn {
		t.Fatal("restart kept the engine on")
	}
	if p.HasFuel {
		t.Fatal("restart kept the carried fuel")
	}
}
