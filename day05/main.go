package main

import (
	"fmt"
	"slices"
	"strconv"
	"strings"

	"aoc2026/utils"
)


func getInput() string {
	values, err := utils.ReadLines("day05/input.txt")
	if err != nil {
		panic(err)
	}
	return values[0]
}

func main() {
	part1()
	part2()
}

func part1() {
	buttons := strings.Split(getInput(), " ")

	type State struct {
		value string
		presses int
	}

	var q utils.Queue[State]
	q.Enqueue(State{"0", 0})

	var reachable_numbers []string

	for item, ok := q.Dequeue(); ok; item, ok = q.Dequeue() {
		if item.presses == 3 {
			continue
		}

		for _, button := range buttons {
			result := applyButton(item.value, button)

			if !slices.Contains(reachable_numbers, result) {
				reachable_numbers = append(reachable_numbers, result)
			}

			q.Enqueue(State{
				value: result,
				presses: item.presses + 1,
			})
		}
	}

	total := 0
	for _, num := range reachable_numbers {
		total += parseInt(num)
	}

	fmt.Println(total)
}

func part2() {
	buttons := strings.Split(getInput(), " ")
	
	var q utils.Queue[string]
	q.Enqueue("0")

	var reachable_numbers []string
	for item, ok := q.Dequeue(); ok; item, ok = q.Dequeue() {
		for _, button := range buttons {
			result := applyButton(item, button)

			if len(result) > 4 {
				continue
			}

			if !slices.Contains(reachable_numbers, result) {
				reachable_numbers = append(reachable_numbers, result)
				q.Enqueue(result)
			}

		}
	}

	total := 0
	for _, num := range reachable_numbers {
		total += parseInt(num)
	}
	
	fmt.Println(total)
}

func applyButton(current string, button string) string {
	if button[1] == '*' {
		return strconv.Itoa(parseInt(current) * parseInt(string(button[2])))
	} else if button[1] == '/' {
		value := parseInt(current) / parseInt(string(button[2]))
		return strconv.Itoa(value)
	} else if button[2] == '-' {
		return strings.ReplaceAll(current, string(button[1]), string(button[4]))
	} else if button[1] == 'o' {
		return strconv.FormatInt(int64(parseInt(current)), 8)
	} else if button[1] == 'b' {
		if len(current) == 1 {
			return "0"
		} else {
			return current[:len(current)-1]
		}
	} else {
		// plain number like [9]
		if current == "0" {
			return string(button[1])
		} else {
			return current + string(button[1])
		}
	}

	panic("Could not identify button " + button)
}

func parseInt(s string) int {
	val, err := strconv.Atoi(s)
	
	if err != nil {
		panic(err)
	}

	return val
}