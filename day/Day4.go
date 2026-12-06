package day

import (
	"AdventOfCode2026/utils"
	"bufio"
	"fmt"
)

func Day4() {
	data := Day4Fetcher()
	Part1Day4(data)
	Part2Day4(data)
}

func Part1Day4(data []string) {
	seqCount := 0

	for _, seq := range data {

		resolved := false

	dataRead:
		for i := 1; !resolved; i++ {
			seqMap := map[int]rune{}
			for ind, char := range seq {
				if char != rune('?') {
					if seqMap[ind%i] == 0 || seqMap[ind%i] == char {
						seqMap[ind%i] = char
					} else {
						continue dataRead
					}
				}
			}

			seqCount += i
			resolved = true
		}
	}

	fmt.Println(seqCount)
}

func Part2Day4(data []string) {
	giantBarcode := ""
	seqCount := 0

	for _, seq := range data {
		giantBarcode += seq
	}

	resolved := false

dataRead:
	for i := 1; !resolved; i++ {
		seqMap := map[int]rune{}
		for ind, char := range giantBarcode {
			if char != rune('?') {
				if seqMap[ind%i] == 0 || seqMap[ind%i] == char {
					seqMap[ind%i] = char
				} else {
					continue dataRead
				}
			}
		}

		seqCount += i
		resolved = true
	}

	fmt.Println(seqCount)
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
