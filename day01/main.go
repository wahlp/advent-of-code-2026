package main

import (
	"fmt"
	"strconv"

	"aoc2026/utils"
)

func main() {
	part1()
	part2()
}

func reduce(arr []utils.ItemCount[string]) int {
	total := 1
	for _, s := range arr {
        num, err := strconv.Atoi(s.Item)
        if err != nil {
            panic(err)
        }
        total *= num
    }
	return total
}

func getInput() []string {
	values, err := utils.ReadLines("day01/input.txt")
	if err != nil {
		panic(err)
	}
	return values
}

func part1() { 
	values := getInput()

	freqList := utils.MostCommon(values)
	top3 := freqList[:3]

	answer := reduce(top3)
	fmt.Println(answer)
}

func part2() {
	values := getInput()

	freqList := utils.MostCommon(values)
	top3 := freqList[len(freqList)-3:]

	answer := reduce(top3)
	fmt.Println(answer)
}