package day

import (
	"AdventOfCode2026/utils"
	"bufio"
	"fmt"
	"regexp"
	"strconv"
	"strings"
)

func Day7() {
	data := Day7Fetcher()

	Part1Day7(data)
	// Part2Day7(data)
}

func Part1Day7(data []string) {
	instruMap := GetInstruMap(data)
	shovelCoord := RecursiveSearcher("SHOVEL", instruMap)
	fmt.Println("Part 1 : " + strconv.Itoa(shovelCoord.x) + "," + strconv.Itoa(shovelCoord.y))
}

func Part2Day7(data []string) {
	instruMap := GetInstruMap(data)
	shovelCoord := RecursiveSearcher("X", instruMap)
	fmt.Println("Part 2 : " + strconv.Itoa(shovelCoord.x) + "," + strconv.Itoa(shovelCoord.y))
}

func RecursiveSearcher(key string, instruMap map[string]string) Coordinates {
	instru := instruMap[key]

	fmt.Println(instru)

	getXY := func() (int, int) {
		numRe := regexp.MustCompile(`[+-]?\d+`)
		match := numRe.FindAllString(instru, -1)
		x, err := strconv.Atoi(match[0])
		if err != nil {
			panic(err)
		}

		y, err := strconv.Atoi(match[1])
		if err != nil {
			panic(err)
		}

		return x, y
	}

	switch {
	case strings.Contains(instru, "at"):
		x, y := getXY()
		return Coordinates{x, y}
	case strings.Contains(instru, "from"):
		x, y := getXY()

		keyRe := regexp.MustCompile(`\S+`)
		match := keyRe.FindAllString(instru, -1)

		wantedCoords := RecursiveSearcher(match[len(match)-1], instruMap)

		return Coordinates{wantedCoords.x + x, wantedCoords.y + y}
	case strings.Contains(instru, "between"):
		splits := strings.Split(instru, " ")

		coord1 := RecursiveSearcher(splits[len(splits)-3], instruMap)
		coord2 := RecursiveSearcher(splits[len(splits)-1], instruMap)

		return Coordinates{(coord1.x + coord2.x) / 2, (coord1.y + coord2.y) / 2}
	}

	panic("Instructions not valid")
}

func GetInstruMap(data []string) map[string]string {
	instruMap := map[string]string{}
	keyRe := regexp.MustCompile(`\S+`)

	for _, instru := range data {
		match := keyRe.FindStringSubmatch(instru)

		if match[0] == "NQMQK"  {
			if !(strings.Contains(instru, "SDQV")){
				fmt.Println("UI")
				instruMap[match[0]] = instru[len([]rune(match[0])):]
			}
		}else{
			instruMap[match[0]] = instru[len([]rune(match[0])):]
		}
	}

	return instruMap
}

func Day7Fetcher() []string {
	url := "https://adventofcode.com/2026/day/7/input"
	resp, err := utils.DataFetcher(url)

	if err != nil {
		defer resp.Body.Close()
		panic(err)
	}

	var data []string

	scanner := bufio.NewScanner(resp.Body)

	for scanner.Scan() {
		line := scanner.Text()

		data = append(data, line)
	}

	if err := scanner.Err(); err != nil {
		panic(err)
	}

	return data
}
