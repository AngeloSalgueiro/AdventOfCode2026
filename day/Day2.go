package day

import (
	"AdventOfCode2026/utils"
	"fmt"
	"io"
	"log"
	"strings"
)

func Day2() {
	robotPath := Day2Fetcher()
	Day2Part1(robotPath)
	Day2Part2(robotPath)
}

func Day2Part1(robotPath string) {
	pathMap := map[string]int{"r": 0, "o": 1, "y": 2, "g": 3, "b": 4, "v": 5}

	var totalDist int
	var lastWaypoint string

	for _, waypoint := range robotPath {
		waypointString := string(waypoint)

		if lastWaypoint == "" {

			totalDist += pathMap[waypointString]
		} else {
			waypointValue := pathMap[waypointString]
			lastWaypointValue := pathMap[lastWaypoint]

			switch {
			case waypointValue < lastWaypointValue:
				totalDist += 6 - (lastWaypointValue - waypointValue)
			case waypointValue > lastWaypointValue:
				totalDist += waypointValue - lastWaypointValue
			case waypointValue == lastWaypointValue:
				totalDist += 6
			}
		}
		lastWaypoint = waypointString
	}

	fmt.Println(totalDist)
}

func Day2Part2(robotPath string) {
	pathMap := map[string]int{"r": 0, "o": 1, "y": 2, "g": 3, "b": 4, "v": 5}
	brutPath := []string{"", "", "", "", "", ""}

	for _, waypoint := range robotPath {
		waypointString := string(waypoint)
		waypointValue := pathMap[waypointString]

		brutPath[waypointValue] += waypointString
	}

	var s strings.Builder
	s.WriteString(brutPath[0])
	for i := len(brutPath) - 1; i > 0; i-- {
		s.WriteString(brutPath[i])
	}

	optimizedPath := s.String()
	
	Day2Part1(optimizedPath)
}

func Day2Fetcher() string {
	url := "https://adventofcode.com/2026/day/2/input"
	resp, err := utils.DataFetcher(url)

	if err != nil {
		defer resp.Body.Close()
		panic(err)
	}

	responseData, err := io.ReadAll(resp.Body)
	if err != nil {
		log.Fatal(err)
	}

	responseString := string(responseData)

	return responseString
}
