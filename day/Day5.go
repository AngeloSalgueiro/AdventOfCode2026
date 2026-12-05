package day

import (
	"AdventOfCode2026/utils"
	"bufio"
	"fmt"
	"regexp"
	"strconv"
	"strings"
)

func Day5() {
	data := Day5Fetcher()
	// Part1Day5(data)
	Part2Day5(data)
}

func Part1Day5(data []string) map[int]int {
	allValues := map[int]int{}

	for _, butt1 := range data {
		tempNum := 0
		tempNum1 := ParseButton(butt1, tempNum)
		allValues[tempNum1]++
		for _, butt2 := range data {
			tempNum2 := ParseButton(butt2, tempNum1)
			allValues[tempNum2]++
			for _, butt3 := range data {
				tempNum = ParseButton(butt3, tempNum2)
				allValues[tempNum]++
			}
		}
	}

	valuesSum := 0

	for ind, _ := range allValues {
		valuesSum += ind
	}

	fmt.Println(valuesSum)
	return allValues
}

func Part2Day5(data []string) {
	allValues := map[int]int{}
	var recur func(num int)

	recur = func(num int) {
		for _, butt1 := range data {
			tempNum := ParseButton(butt1, num)

			if allValues[tempNum] != 0 {
				continue
			}

			if tempNum/10000 == 0 && tempNum != 0 {
				allValues[tempNum]++
				recur(tempNum)
				continue
			}
			allValues[num]++

			// fmt.Println(allValues)

		}
	}

	recur(0)

	valuesSum := 0

	for ind, _ := range allValues {
		valuesSum += ind
	}

	fmt.Println(valuesSum)
}

func ParseButton(button string, number int) int {
	numRe := regexp.MustCompile(`\[(\d+)\]`)
	multRe := regexp.MustCompile(`\[[*](\d+)\]`)
	divRe := regexp.MustCompile(`\[[/](\d+)\]`)
	switchRe := regexp.MustCompile(`\[(\d+)[-][>](\d+)\]`)

	switch {
	case button == "[bksp]":
		stringNum := strconv.Itoa(number)
		if len(stringNum) > 1 {
			stringNum = stringNum[:len(stringNum)-1]
			n, err := strconv.Atoi(stringNum)

			if err != nil {
				panic(err)
			}
			return n
		}
		return number
	case button == "[oct]":
		if number != 0 {
			return Base10ToBase8(number)
		}
		return number
	case numRe.MatchString(button):
		match := numRe.FindStringSubmatch(button)
		if len(match) > 1 {
			if number == 0 {
				n, err := strconv.Atoi(match[1])
				if err != nil {
					panic(err)
				}
				return n
			}

			str := strconv.Itoa(number) + match[1]
			n, err := strconv.Atoi(str)
			if err != nil {
				panic(err)
			}
			return n
		}
	case multRe.MatchString(button):
		match := multRe.FindStringSubmatch(button)
		if len(match) > 1 {
			n, err := strconv.Atoi(match[1])
			if err != nil {
				panic(err)
			}
			return number * n
		}
	case divRe.MatchString(button):
		match := divRe.FindStringSubmatch(button)
		if len(match) > 1 {
			n, err := strconv.Atoi(match[1])
			if err != nil {
				panic(err)
			}
			return number / n
		}
	case switchRe.MatchString(button):
		match := switchRe.FindStringSubmatch(button)
		if len(match) > 2 {
			strNum := strconv.Itoa(number)
			newStr := strings.ReplaceAll(strNum, match[1], match[2])

			n, err := strconv.Atoi(newStr)
			if err != nil {
				panic(err)
			}
			return n
		}
	}

	return number
}

func Base10ToBase8(number int) int {
	if number == 0 {
		return 0
	}

	result, place := 0, 1
	for number > 0 {
		result += (number % 8) * place
		number /= 8
		place *= 10
	}

	return result
}

func Day5Fetcher() []string {
	url := "https://adventofcode.com/2026/day/5/input"
	resp, err := utils.DataFetcher(url)

	if err != nil {
		defer resp.Body.Close()
		panic(err)
	}

	var data []string

	scanner := bufio.NewScanner(resp.Body)

	for scanner.Scan() {
		line := scanner.Text()

		data = strings.Split(line, " ")
	}

	if err := scanner.Err(); err != nil {
		panic(err)
	}

	return data
}
