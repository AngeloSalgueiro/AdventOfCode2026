package day

import (
	"bufio"
	"fmt"
	"net/http"
	"os"
	"strconv"
)

func Day1() {
	data := Day1Fetcher()

	Part1(data)
	Part2(data)
}

type Entry struct {
		Key   int
		Value int
	}

func Part1(data []int) {
	data_map := map[int]int{}

	for _, i := range data {
		data_map[i]++
	}

	top := make([]Entry, 0, 3)

	for key, value := range data_map {
		i := 0
		for i < len(top) && top[i].Value >= value {
			i++
		}

		if i < 3 {
			top = append(top, Entry{})
			copy(top[i+1:], top[i:])
			top[i] = Entry{Key: key, Value: value}

			if len(top) > 3 {
				top = top[:3]
			}
		}
	}

	fmt.Println("part 1 answer :", top[0].Key * top[1].Key * top[2].Key)
}

func Part2(data []int) {
	data_map := map[int]int{}

	for _, i := range data {
		data_map[i]++
	}

	bot := make([]Entry, 0, 3)

	for key, value := range data_map {
		i := 0
		for i < len(bot) && bot[i].Value <= value {
			i++
		}

		if i < 3 {
			bot = append(bot, Entry{})
			copy(bot[i+1:], bot[i:])
			bot[i] = Entry{Key: key, Value: value}

			if len(bot) > 3 {
				bot = bot[:3]
			}
		}
	}

	fmt.Println("part 2 answer :", bot[0].Key * bot[1].Key * bot[2].Key)
}

func Day1Fetcher() []int {
	url := "https://adventofcode.com/2026/day/1/input"

	req, err := http.NewRequest(http.MethodGet, url, nil)
	if err != nil {
		panic(err)
	}

	session := os.Getenv("AOC_SESSION")
	req.AddCookie(&http.Cookie{Name: "session", Value: session})

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		panic(err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		panic(fmt.Sprintf("unexpected status: %s", resp.Status))
	}

	var data []int

	scanner := bufio.NewScanner(resp.Body)

	for scanner.Scan() {
		n, err := strconv.Atoi(scanner.Text())
		if err != nil {
			panic(err)
		}

		data = append(data, n)
	}

	if err := scanner.Err(); err != nil {
		panic(err)
	}

	return data
}
