package day

import (
	"AdventOfCode2026/utils"
	"bufio"
	"fmt"
	"regexp"
	"strconv"
	"strings"
)

func Day6() {
	data := Day6Fetcher()

	// Part1Day6(data)
	Part2Day6(data)
}

type Light struct {
	num        int
	connLights []*Light
}

type Coordinates struct {
	x int
	y int
}

func (l Light) String() string {
	var b strings.Builder
	b.WriteString(strconv.Itoa(l.num))
	b.WriteString(" [")

	for i, sl := range l.connLights {
		if sl == nil {
			continue
		}
		if i > 0 {
			b.WriteString(", ")
		}
		b.WriteString(strconv.Itoa(sl.num))
	}

	b.WriteString("]")
	return b.String()
}

func Part1Day6(data []string) {
	lightMap := GetLightMap(data)
	borders := []Light{}

	for _, val := range lightMap {
		if len(val.connLights) == 2 {
			borders = append(borders, *val)
		}
	}

	chosenBorder := borders[0]
	sideLights := []Light{}

	for _, light := range chosenBorder.connLights {
		if len(light.connLights) == 3 {
			sideLights = append(sideLights, chosenBorder)
			chosenBorder = *light
			break
		}
	}

	for len(chosenBorder.connLights) != 2 {
		for _, light := range chosenBorder.connLights {

			if len(light.connLights) == 2 && light.num != sideLights[len(sideLights)-1].num {
				sideLights = append(sideLights, chosenBorder)
				chosenBorder = *light
				break

			}

			if len(light.connLights) == 3 && light.num != sideLights[len(sideLights)-1].num {
				sideLights = append(sideLights, chosenBorder)
				chosenBorder = *light
				break
			}
		}
	}

	sideLights = append(sideLights, chosenBorder)

	nextToLights := [2]Light{sideLights[19], sideLights[21]}
	middleLight := sideLights[20]
	previousLight := sideLights[20]

	for i := 0; i < (len(sideLights)-1)/2; i++ {
		temp := GetTopLight(middleLight, nextToLights, previousLight)

		nextToLights[0] = temp[1]
		nextToLights[1] = temp[2]
		previousLight = middleLight
		middleLight = temp[0]
	}

	fmt.Println(middleLight.num)
}

func Part2Day6(data []string) {
	lightMap := GetLightMap(data)
	borders := []Light{}

	for _, val := range lightMap {
		if len(val.connLights) == 2 {
			borders = append(borders, *val)
		}
	}

	chosenBorder := borders[0]
	sideLights := []Light{}

	for _, light := range chosenBorder.connLights {
		if len(light.connLights) == 3 {
			sideLights = append(sideLights, chosenBorder)
			chosenBorder = *light
			break
		}
	}

	for len(chosenBorder.connLights) != 2 {
		for _, light := range chosenBorder.connLights {

			if len(light.connLights) == 2 && light.num != sideLights[len(sideLights)-1].num {
				sideLights = append(sideLights, chosenBorder)
				chosenBorder = *light
				sideLights = append(sideLights, chosenBorder)
				break
			}

			if len(light.connLights) == 3 && light.num != sideLights[len(sideLights)-1].num {
				sideLights = append(sideLights, chosenBorder)
				chosenBorder = *light
				break
			}
		}
	}

	lightGrid := [41][41]Light{[41]Light(sideLights)}

	for j := 0; j < len(sideLights)-2; j++ {
		nextToLights := [2]Light{sideLights[j], sideLights[j+2]}
		middleLight := sideLights[j+1]
		previousLight := sideLights[j+1]

		for i := 1; i < len(sideLights); i++ {
			temp := GetTopLight(middleLight, nextToLights, previousLight)
			lightGrid[i][j] = temp[1]
			lightGrid[i][j+2] = temp[2]
			lightGrid[i][j+1] = temp[0]
			nextToLights[0] = temp[1]
			nextToLights[1] = temp[2]
			previousLight = middleLight
			middleLight = temp[0]
		}
	}

	var coor1 Coordinates
	var coor2 Coordinates
	var coor3 Coordinates
	var coor2026 Coordinates

	for x, XsideLights := range lightGrid {
		for y, l := range XsideLights {
			if l.num == 1 {
				coor1 = Coordinates{x, y}
			}
			if l.num == 2 {
				coor2 = Coordinates{x, y}
			}
			if l.num == 3 {
				coor3 = Coordinates{x, y}
			}
			if l.num == 2026 {
				coor2026 = Coordinates{x, y}
			}
		}
	}

	fmt.Println(coor1)
	fmt.Println(coor2)
	fmt.Println(coor3)
	for !(coor2.x < coor1.x &&
		coor1.x < coor3.x &&
		coor1.y < coor3.y &&
		coor3.y < coor2.y) {

		coor1.x, coor1.y = coor1.y, len(lightGrid)-coor1.x-1
		coor2.x, coor2.y = coor2.y, len(lightGrid)-coor2.x-1
		coor3.x, coor3.y = coor3.y, len(lightGrid)-coor3.x-1
		coor2026.x, coor2026.y = coor2026.y, len(lightGrid)-coor2026.x-1

		// fmt.Println(coor1)
	}

	// fmt.Println("47,30", "29,59", "56,35")
	// fmt.Println(coor1, coor2, coor3)
	xOffset := 47 - coor1.x
	yOffset := 30 - coor1.y

	// fmt.Println(xOffset, yOffset)
	fmt.Println(coor2026.x+xOffset, coor2026.y+yOffset)

	// 	switch {
	// 	case coor2.x < coor1.x &&
	// 		coor1.x < coor3.x &&
	// 		coor1.y < coor3.y &&
	// 		coor3.y < coor2.y:
	// 		fmt.Println("47,30", "29,59", "56,35")
	// 		fmt.Println(coor1, coor2, coor3)
	// 		xOffset := 47 - coor1.x
	// 		yOffset := 30 - coor1.y
	//
	// 		fmt.Println(xOffset, yOffset)
	// 		fmt.Println(coor2026.x+xOffset, coor2026.y+yOffset)
	// 	}
}

func GetTopLight(middleLight Light, nearLights [2]Light, previousLight Light) [3]Light {
	contains := func(light *Light, lightList []Light) bool {
		for _, l := range lightList {
			if light.num == l.num {
				return true
			}
		}
		return false
	}

	getSideTopLight := func(light *Light, sideLight Light) Light {
		for _, sl := range sideLight.connLights {
			if sl.num != middleLight.num {
				for _, l := range sl.connLights {
					if light.num == l.num {
						return *sl
					}
				}
			}
		}

		panic("dsfd")
	}

	for _, light := range middleLight.connLights {
		if light.num != previousLight.num && !contains(light, nearLights[:]) {

			return [3]Light{*light, getSideTopLight(light, nearLights[0]), getSideTopLight(light, nearLights[1])}
		}
	}

	panic("dsdsf")
}

func GetLightMap(data []string) map[int]*Light {
	lightMap := map[int]*Light{}
	numRe := regexp.MustCompile(`\d+`)

	getLight := func(id int) *Light {
		if light, ok := lightMap[id]; ok {
			return light
		}
		light := &Light{id, []*Light{}}
		lightMap[id] = light
		return light
	}

	for _, str := range data {
		match := numRe.FindAllString(str, -1)
		if len(match) == 0 {
			continue
		}

		src, err := strconv.Atoi(match[0])
		if err != nil {
			panic(err)
		}
		srcLight := getLight(src)

		for _, m := range match[1:] {
			mi, err := strconv.Atoi(m)
			if err != nil {
				panic(err)
			}

			subLight := getLight(mi)
			subLight.connLights = append(subLight.connLights, srcLight)
			srcLight.connLights = append(srcLight.connLights, subLight)
		}
	}

	return lightMap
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
