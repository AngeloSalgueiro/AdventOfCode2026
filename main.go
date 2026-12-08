package main

import (
	"AdventOfCode2026/day"
	"log"

	"github.com/joho/godotenv"
)

func main() {
	if err := godotenv.Load(); err != nil {
		log.Fatal("Error loading .env file")
	}

	// day.Day1()
	// day.Day2()
	// day.Day3()
	// day.Day4()
	// day.Day5()
	// day.Day6()
	day.Day7()
}
