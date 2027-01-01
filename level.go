package main

import (
	"errors"
	"fmt"
	_ "image/png"
	"log"
	"regexp"
	"slices"
	"strconv"
	"strings"

	"github.com/darellanodev/jetpack-game/lib"
	"github.com/darellanodev/jetpack-game/objects"
)

var (
	levels []string
	totalGameLevels int
)

type Level struct {
	enemyX, enemyY      int
	number				int
	title				string
	platformPlaces		[5]string
	floorPlaces			string
}

func NewLevel() *Level {
	
	return &Level{
		number: startingLevel,
		title:  "",
	}
}

func (f * Level) Reinit() {
	f.number = startingLevel
}


func (f *Level) Next() {
	f.number++
	f.Load()
}

func splitLevelLines(level string) []string {
	return strings.Split(strings.ReplaceAll(level, CRLF, "\n"), "\n")
}

func (f *Level) Load()  {

	level := levels[f.number-1]

	levelLines := splitLevelLines(level)

	f.enemyX, f.enemyY, _ = levelEnemyStart(levelLines)
	f.title 			= levelLines[0]
	f.platformPlaces[0] = levelLines[1]
	f.platformPlaces[1] = levelLines[2]
	f.platformPlaces[2] = levelLines[3]
	f.platformPlaces[3] = levelLines[4]
	f.platformPlaces[4] = levelLines[5]
	f.floorPlaces 		= levelLines[6]

}

func isLineValid(line string, platformRow bool) bool {
	if len(line) != 6 {
		return false
	}
	emptyLevelCharacterCount := strings.Count(line, LevelCharacters["empty"])
	platformLevelCharacterCount := strings.Count(line, LevelCharacters["platform"])
	if platformRow {
		platformLevelCharacterCount += strings.Count(line, LevelCharacters["lavaPlatform"])
	}
	normalFloorLevelCharacterCount := strings.Count(line, LevelCharacters["normalFloor"])
	lavaFloorLevelCharacterCount := strings.Count(line, LevelCharacters["lavaFloor"])
	lavaWithDropsFloorLevelCharacterCount := strings.Count(line, LevelCharacters["lavaFloorWithDrops"])

	totalValidCharacters := emptyLevelCharacterCount + normalFloorLevelCharacterCount + lavaFloorLevelCharacterCount + platformLevelCharacterCount + lavaWithDropsFloorLevelCharacterCount
	
	return totalValidCharacters == 6
}

// Seven-line levels retain the original spawn. An optional eighth line
// sets the top-left corner of the enemy sprite in screen pixels.
func levelEnemyStart(lines []string) (int, int, bool) {
	if len(lines) == totalRowsTxt {
		return objects.EnemyStartX, objects.EnemyStartY, true
	}
	if len(lines) != totalRowsTxt+1 {
		return 0, 0, false
	}
	fields := strings.Fields(lines[totalRowsTxt])
	if len(fields) != 3 || fields[0] != "enemy" {
		return 0, 0, false
	}
	x, xErr := strconv.Atoi(fields[1])
	y, yErr := strconv.Atoi(fields[2])
	return x, y, xErr == nil && yErr == nil &&
		x >= 0 && x <= appWidth-objects.EnemySize && y >= 0 && y <= appHeight-objects.EnemySize
}

func isLevelValid(level string) bool {

	lines := splitLevelLines(level)
	if _, _, ok := levelEnemyStart(lines); !ok {
		return false
	}

	result := true
	for i := firstLevelRowTxt; i <= totalLevelRowsTxt; i++ {
		result = result && isLineValid(lines[i], i < totalLevelRowsTxt)
	}

	return result
}

func getLevelEntries() []string {
	entries, err := assets.ReadDir("assets/levels")

	var result []string

	if err != nil {
		log.Fatal(err)
	}

	for _, entry := range entries{
		result = append(result, entry.Name())
	}

	return result
}

func getLevelFiles(entries []string) []string {

	var levelFiles []string

	levelRegex := regexp.MustCompile(`level\d\.txt`)

	for _, entry := range entries{

		levelFile := levelRegex.FindString(entry)
		levelFiles = append(levelFiles, levelFile)
		
	}

	return levelFiles
}

func verifyLevelNames(levelFiles []string) error {

		totalLevels := len(levelFiles)
		
		var searchFile string
		var isCorrect bool
		for i := 1; i <= totalLevels; i++ {
			searchFile = fmt.Sprintf("level%d.txt", i)
			isCorrect = slices.Contains(levelFiles, searchFile)

			if !isCorrect {
				return errors.New("The file " + searchFile + " does not exists")
			}
		}

		return nil
}

func LoadLevels() error {

	levelEntries := getLevelEntries()
	levelFiles := getLevelFiles(levelEntries)
	totalGameLevels = len(levelFiles)

	if totalGameLevels == 0 {
		return errors.New("there are no levels")
	}


	err := verifyLevelNames(levelFiles)

	if err != nil {
		return err
	}

	for i := 1; i <= totalGameLevels; i++ {
		levelPath := fmt.Sprintf("assets/levels/level%d.txt", i)
		levelBytes, err := lib.LoadStaticResource(assets, levelPath)

		level := string(levelBytes)

		if err != nil {
			return err
		}

		if !isLevelValid(level) {
			msg := fmt.Sprintf("level %d (%v) has an invalid format", i, levelPath)
			return errors.New(msg)
		}

		levels = append(levels, level)

	}

	return nil
}

