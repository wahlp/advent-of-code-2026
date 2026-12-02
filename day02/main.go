package main

import (
	"fmt"
	"strings"

	"aoc2026/utils"
)

func main() {
	part1()
	part2()
}

func getInput() string {
	values, err := utils.ReadLines("day02/input.txt")
	if err != nil {
		panic(err)
	}
	return values[0]
}

func part1() {
	sequence := getInput()
	answer := getDistance(sequence)
	fmt.Println(answer)
}

func part2() {
	sequence := getInput()
	counts := utils.CountOccurrences(strings.Split(sequence, ""))

	priorities := "rvbgyo"
	optimal_string := ""
	for _, c := range priorities {
		repetitions := counts[string(c)]
		optimal_string += strings.Repeat(string(c), repetitions)
	}

	answer := getDistance(optimal_string)
	fmt.Println(answer)
}

func getDistance(sequence string) int {
    source := "roygbv"
    total := 0
    prev_char := 'r'
    for _, char := range sequence {
        index := strings.IndexRune(source, prev_char)
        source_rotated := source[index+1:] + source[:index+1]
        dist := strings.IndexRune(source_rotated, char) + 1
        total += dist
        prev_char = char
	}
    return total
}