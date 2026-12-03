package main

import (
	"fmt"
	"strings"

	filehandler "github.com/bata94/aoc26/file_handler"
)

const (
	PATH_DATA_EXAMPLE = "day03/dataExample.txt"
	PATH_DATA_EXAMPLE2 = "day03/dataExample2.txt"
	PATH_DATA = "day03/data.txt"
)

var (
	MAP_PATHS_1 = []string{
		PATH_DATA_EXAMPLE,
		PATH_DATA,
	}
	MAP_PATHS_2 = []string{
		PATH_DATA_EXAMPLE2,
		PATH_DATA,
	}
)

type MapTileContent int
const (
	ContentGround MapTileContent = iota
	ContentTree
)

func (c MapTileContent) ToString() string {
	switch c {
	case ContentGround:
		return "."
	case ContentTree:
		return "#"
	default:
		panic("Invalid MapTileContent")
	}
}

func FromStringToMapTileContent(s string) MapTileContent {
	switch s {
	case ".":
		return ContentGround
	case "#":
		return ContentTree
	default:
		panic("Invalid MapTileContent")
	}
}

type MapTile struct {
	PosX, PosY int
	Content MapTileContent
}

func (t MapTile) CheckForSquares(m Map, rotation bool) int {
	squares := 0
	if t.Content != ContentTree || t.PosY == len(m.Tiles[0]) - 1 || t.PosX == len(m.Tiles) - 1 {
		return squares
	}

	maxSide := min(
		len(m.Tiles[t.PosY]) - (t.PosY + 1),
		len(m.Tiles) - (t.PosX + 1),
	)

	if maxSide <= 0 {
		return squares
	}

	if rotation {
		// TODO: Impl
	}
	for i := 1; i <= maxSide; i++ {
		corners := [][]int{
			{t.PosX, t.PosY},					// TopLeft
			{t.PosX, t.PosY + i},			// TopRight
			{t.PosX + i, t.PosY},			// BotLeft
			{t.PosX + i, t.PosY + i},	// BotRight
		}
		validSquare := true

		for _, c := range(corners) {
			if c[0] >= len(m.Tiles) || c[1] >= len(m.Tiles) || m.Tiles[c[0]][c[1]].Content != ContentTree {
				validSquare = false
				break
			}
		}
		if validSquare {
			squares += 1
		}
	}

	return squares
}

type Map struct {
	Tiles [][]MapTile
}

func (m Map) Print() {
	var printMap strings.Builder
	for _, r := range(m.Tiles) {
		var printRow strings.Builder
		for _, t := range(r) {
			printRow.WriteString(t.Content.ToString())
		}
		fmt.Fprint(&printMap, printRow.String(), "\n")
	}
	fmt.Print(printMap.String())
}

func (m Map) CalcSquares(rotation bool) int {
	squares := 0

	for _, l := range(m.Tiles) {
		for _, t := range(l) {
			squares += t.CheckForSquares(m, rotation)
		}
	}

	return squares
}

func main() {
	fmt.Println("Puzzle 1")
	for _, p := range(MAP_PATHS_1) {
		fmt.Println("Reading: ", p)
		data, err := filehandler.ReadLines(p)
		if err != nil {
			panic(err)
		} else if len(data) == 0 {
			panic("No Data")
		}

		maps := []Map{}
		curMap := Map{}
		x := 0
		for _, line := range(data) {
			if len(line) == 0 {
				maps = append(maps, curMap)
				curMap = Map{}
				x = 0
				continue
			}

			curRow := []MapTile{}
			for y, c := range(line) {
				curRow = append(curRow, MapTile{
					PosX:    x,
					PosY:    y,
					Content: FromStringToMapTileContent(string(c)),
				})
			}
			curMap.Tiles = append(curMap.Tiles,curRow)
			x ++
		}
		maps = append(maps, curMap)

		for i, m := range(maps) {
			// m.Print()
			fmt.Printf("Map %v: Contains %v squares\n", i+1, m.CalcSquares(false))
		}
	}

	fmt.Println("Puzzle 2")
	for _, p := range(MAP_PATHS_2) {
		fmt.Println("Reading: ", p)
		data, err := filehandler.ReadLines(p)
		if err != nil {
			panic(err)
		} else if len(data) == 0 {
			panic("No Data")
		}

		maps := []Map{}
		curMap := Map{}
		x := 0
		for _, line := range(data) {
			if len(line) == 0 {
				maps = append(maps, curMap)
				curMap = Map{}
				x = 0
				continue
			}

			curRow := []MapTile{}
			for y, c := range(line) {
				curRow = append(curRow, MapTile{
					PosX:    x,
					PosY:    y,
					Content: FromStringToMapTileContent(string(c)),
				})
			}
			curMap.Tiles = append(curMap.Tiles,curRow)
			x ++
		}
		maps = append(maps, curMap)

		for i, m := range(maps) {
			// m.Print()
			fmt.Printf("Map %v: Contains %v squares\n", i+1, m.CalcSquares(true))
		}
	}
}
