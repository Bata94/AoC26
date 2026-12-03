package main

import (
	"strings"
	"fmt"
	"slices"

	filehandler "github.com/bata94/aoc26/file_handler"
)

type Waypoint struct {
	Name string
	ID rune
}

type WaypointOcc struct {
	Occ int
	Waypoint Waypoint
}

const (
	PATH_DATA_EXAMPLE = "day02/dataExample.txt"
	PATH_DATA = "day02/data.txt"
	START_RUNE = 'r'
)

var (
	WAYPOINTS = []Waypoint{
		{Name: "red", ID: 'r'},
		{Name: "orange", ID: 'o'},
		{Name: "yellow", ID: 'y'},
		{Name: "green", ID: 'g'},
		{Name: "blue", ID: 'b'},
		{Name: "violet", ID: 'v'},
	}
	PROGRAM_PATHS = []string{
		PATH_DATA_EXAMPLE,
		PATH_DATA,
	}
)

func getDistToNextWaypoint(lastW, curW rune) int {
	distance := slices.IndexFunc(WAYPOINTS, func(w Waypoint) bool {return w.ID == curW}) - slices.IndexFunc(WAYPOINTS, func(w Waypoint) bool {return w.ID == lastW})
	if distance <= 0 {
		distance = distance + len(WAYPOINTS)
	}

	return distance
}

func getAvailableWaypoints(occ []WaypointOcc) []rune {
	retLs := []rune{}

	for _, o := range(occ) {
		if o.Occ != 0 {
			retLs = append(retLs, o.Waypoint.ID)
		}
	}

	return retLs
}

func getFurthestWaypoint(curW rune, availableW []rune) int {
	index := -1
	largestStep := -1

	for i, w := range(availableW) {
		step := getDistToNextWaypoint(curW, w)

		if step > largestStep {
			largestStep = step
			index = i
		}
	}

	return index
}

func main() {
	fmt.Println("---")
	fmt.Println("Follow Instructions")
	fmt.Println("---")
	for _, p := range(PROGRAM_PATHS) {
		fmt.Println("Reading: ", p)
		data, err := filehandler.ReadLines(p)
		if err != nil {
			panic(err)
		} else if len(data) == 0 {
			panic("No Data")
		}

		for _, progam := range(data) {
			dist := 0
			lastW := START_RUNE
			for _, inst := range(progam) {
				dist += getDistToNextWaypoint(lastW, inst)
				lastW = inst
			}

			fmt.Println("Distance traveled: ", dist)
			fmt.Println("---")
		}
	}

	fmt.Println("---")
	fmt.Println("Reorder Instructions")
	fmt.Println("---")

	for _, p := range(PROGRAM_PATHS) {
		fmt.Println("Reading: ", p)
		data, err := filehandler.ReadLines(p)
		if err != nil {
			panic(err)
		} else if len(data) == 0 {
			panic("No Data")
		}

		for _, progam := range(data) {
			p := []WaypointOcc{}
			for _, w := range(WAYPOINTS) {
				p = append(p, WaypointOcc{Occ: 0, Waypoint: w})
			}
			for _, inst := range(progam) {
				p[slices.IndexFunc(p, func(wayOcc WaypointOcc) bool {return wayOcc.Waypoint.ID == inst})].Occ += 1
			}

			lastW := START_RUNE
			var instructions strings.Builder
			for range len(p) {
				availableWLs := getAvailableWaypoints(p)
				if len(availableWLs) == 0 {
					break
				}
				furthestWi := getFurthestWaypoint(lastW, availableWLs)
				i := slices.IndexFunc(p, func(w WaypointOcc) bool {return availableWLs[furthestWi] == w.Waypoint.ID})

				for range p[i].Occ {
					instructions.WriteString(string(p[i].Waypoint.ID))
				}

				p[i].Occ = 0
				lastW = p[i].Waypoint.ID
			}

			fmt.Println("Old Instructions: ", progam)
			fmt.Println("New Instructions: ", instructions.String())

			dist := 0
			lastW = START_RUNE
			for _, inst := range(instructions).String() {
				dist += getDistToNextWaypoint(lastW, inst)
				lastW = inst
			}

			fmt.Println("Distance traveled: ", dist)
			fmt.Println("---")
		}
	}
}
