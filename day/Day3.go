package day

import (
	"AdventOfCode2026/utils"
	"bufio"
	"fmt"
)

func Day3() {
	data := Day3Fetcher()

	fmt.Println("Part1", Part1Day3(data))
	fmt.Print("Part2 ")
	Part2Day3(data)
}

func Part1Day3(data [][]string) int {
	numSquare := 0

	for u := range len(data) {
		for i := range len(data) {
			if data[u][i] == "#" {
				for j := u + 1; j < len(data); j++ {
					if i+(j-u) < len(data) {
						if data[j][i] == "#" && data[j][i+(j-u)] == "#" && data[u][i+(j-u)] == "#" {
							numSquare++
						}
					}
				}
			}
		}
	}

	return numSquare
}

func Part2Day3(data [][]string) {
	numSquare := Part1Day3(data)

	for u := range len(data) {
		for i := range len(data) {
			if data[u][i] == "#" && i != 0 {
				for j := i - 1; j >= 0; j-- {
					if u+1 < len(data) {
						for k := u + 1; k < len(data); k++ {

							if i+(k-u) < len(data) && j+(k-u) < len(data) && k+(i-j) < len(data) {
								if data[k][j] == "#" && data[u+i-j][i+(k-u)] == "#" && data[k+(i-j)][j+(k-u)] == "#" {
									numSquare++
								}
							}
						}
					}
				}
			}
		}
	}

	fmt.Println(numSquare)
}

func Day3Fetcher() [][]string {
	url := "https://adventofcode.com/2026/day/3/input"
	resp, err := utils.DataFetcher(url)

	if err != nil {
		defer resp.Body.Close()
		panic(err)
	}

	var data [][]string

	scanner := bufio.NewScanner(resp.Body)

	// 	input :=
	// 		`#.###
	// .##.#
	// ##.##
	// .#.#.
	// .##.#
	// `
	//
	// 	scanner := bufio.NewScanner(strings.NewReader(input))

	for scanner.Scan() {
		line := scanner.Text()

		row := []string{}

		for _, char := range line {
			row = append(row, string(char))
		}

		data = append(data, row)
	}

	if err := scanner.Err(); err != nil {
		panic(err)
	}

	return data
}
