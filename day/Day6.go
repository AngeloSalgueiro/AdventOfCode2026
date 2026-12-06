package day

import (
	"AdventOfCode2026/utils"
	"bufio"
	"fmt"
	"regexp"
	"strconv"
)

func Day6() {
	data := Day6Fetcher()


	
	Part1Day6(data)
	// Part2Day6(data)
}

type Light struct {
	num int
	// 0 top 1 right 2 bot 3 left
	connLights [4]*Light
}

func Part1Day6(data []string) {
	lightMap := map[int]Light{}

	numRe := regexp.MustCompile(`\d+`)

	for _, str := range data {
		match := numRe.FindAllString(str, -1)

		src, err := strconv.Atoi(match[0])
		if err != nil {
			panic(err)
		}

		var srcLight Light
		value, ok := lightMap[src]

		if ok {
			srcLight = value
		} else {
			srcLight = Light{src, [4]*Light{}}
		}

		for _, m := range match[1:] {
			mi, err := strconv.Atoi(m)
			if err != nil {
				panic(err)
			}

			for index, light := range srcLight.connLights {
				if light == nil {
					var subLight Light
					value, ok := lightMap[mi]

					if ok {
						subLight = value
					} else {
						subLight = Light{mi, [4]*Light{}}
					}

					if subLight.connLights[(index+2)%4] != nil {
						continue
					}

					subLight.connLights[(index+2)%4] = &srcLight
					srcLight.connLights[index] = &subLight
					lightMap[mi] = subLight
					break
				}

			}
		}

		lightMap[src] = srcLight
	}

	fmt.Println(len(lightMap))

	// longuestWidth := 0
	// var lightWLong Light

	// for _, light := range lightMap {
	// 	currentLight := light

	// 	i := 0
	// 	for currentLight.connLights[1] != nil {
	// 		currentLight = *currentLight.connLights[1]
	// 		i++
	// 	}

	// 	if longuestWidth < i {
	// 		longuestWidth = i
	// 		lightWLong = light
	// 	}
	// }

	// fmt.Println(longuestWidth, lightWLong)

	// requestedLight := lightWLong
	// for i := 0; i < longuestWidth/2; i++ {
	// 	requestedLight = *requestedLight.connLights[1]
	// }

	// fmt.Println(requestedLight)
}

func Part2Day6(data []string) {
}

func Day6Fetcher() []string {
	url := "https://adventofcode.com/2026/day/6/input"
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
