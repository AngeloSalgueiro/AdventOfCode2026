package day

import (
	"AdventOfCode2026/utils"
	"bufio"
	"fmt"
)

func Day4() {
	data := Day4Fetcher()
	Part1Day4(data)
}

func Part1Day4(data []string) {
	seqCount := 0

dataRead:
	for _, seq := range data {
		letterMap := map[rune][]int{}
		// seqLen := len(seq)
		for i, char := range seq {
			letterMap[char] = append(letterMap[char], i)
		}

		if len(letterMap) <= 1 {
			fmt.Println(letterMap)
			seqCount++
			continue dataRead
		}

		if len(letterMap) == 2 {
			// for key, value := range letterMap {
			// 	modulo := value[0]%2 == 0

			// 	if SameModulo(){
					
			// 	}
			// }

			continue dataRead
		}

		// fmt.Println(letterMap)
	}

	fmt.Println(seqCount)
}

func InvModulo(modulo int) int {
	if modulo == 0 {
		return 1
	}
	return 0
}

func SameModulo(list []int, modulo int) bool {
	for _, v := range list {
		if v%2 != modulo {
			return false
		}
	}

	return true
}

func Part2Day4(data []string) {

}

func Day4Fetcher() []string {
	url := "https://adventofcode.com/2026/day/4/input"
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
