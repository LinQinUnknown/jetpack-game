package main

import (
	"strings"
	"testing"
)

func TestLevelLineEndings(t *testing.T) {
	previous := levels
	t.Cleanup(func() { levels = previous })

	rows := []string{"example", "000000", "-00000", "0-0000", "000000", "000000", "113111"}
	for _, tc := range []struct {
		name, ending string
	}{
		{"LF", "\n"},
		{"CRLF", "\r\n"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			input := strings.Join(rows, tc.ending)
			if !isLevelValid(input) {
				t.Fatal("valid level rejected")
			}
			if isLevelValid(input + tc.ending + "000000") {
				t.Error("extra row accepted")
			}

			levels = []string{input}
			level := &Level{number: 1}
			level.Load()
			if level.title != rows[0] || level.floorPlaces != rows[6] {
				t.Errorf("title %q, floor %q", level.title, level.floorPlaces)
			}
			for i, row := range level.platformPlaces {
				if row != rows[i+1] {
					t.Errorf("platform %d = %q, want %q", i, row, rows[i+1])
				}
			}
		})
	}
}

func TestLoadEmbeddedLevels(t *testing.T) {
	previous, count := levels, totalGameLevels
	t.Cleanup(func() { levels, totalGameLevels = previous, count })
	levels = nil
	if err := LoadLevels(); err != nil {
		t.Fatal(err)
	}
}
