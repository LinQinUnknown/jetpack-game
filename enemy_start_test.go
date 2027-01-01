package main

import "testing"

const enemyTestLevel = "Planet\n000000\n000000\n000000\n000000\n000000\n111111"

func TestLevelEnemyStart(t *testing.T) {
	for _, line := range []string{"enemy 240 300", "enemy 0 0", "enemy 896 640"} {
		if !isLevelValid(enemyTestLevel + "\n" + line) {
			t.Errorf("rejected %q", line)
		}
	}
	for _, line := range []string{"enemy 1", "enemy x 100", "enemy -1 1", "enemy 897 40", "enemy 20 641", "enemy 1 2 3", "111111"} {
		if isLevelValid(enemyTestLevel + "\n" + line) {
			t.Errorf("accepted %q", line)
		}
	}
}

func TestLevelLoadResetsEnemyStart(t *testing.T) {
	original := levels
	t.Cleanup(func() { levels = original })
	levels = []string{enemyTestLevel + "\r\nenemy 240 300", enemyTestLevel}
	level := NewLevel()
	level.Next()
	if level.enemyX != 240 || level.enemyY != 300 {
		t.Fatalf("custom start = (%d, %d)", level.enemyX, level.enemyY)
	}
	level.Next()
	if level.enemyX != 187 || level.enemyY != 500 {
		t.Fatalf("legacy start = (%d, %d)", level.enemyX, level.enemyY)
	}
}
