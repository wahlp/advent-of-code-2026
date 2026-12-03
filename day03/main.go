package main

import (
	"fmt"
	"slices"

	"aoc2026/utils"
)


func getInput() []string {
	values, err := utils.ReadLines("day03/input.txt")
	if err != nil {
		panic(err)
	}
	return values
}

func main() {
	part1()
	part2()
}


type Vector struct {
	dy int
	dx int
}

func (v Vector) Rotate() Vector {
	return Vector{
		dy: v.dx,
		dx: -v.dy,
	}
}

type Coord struct {
	Y int
	X int
}

func (c Coord) ApplyVector(v Vector) Coord {
	return Coord{
		Y: c.Y + v.dy,
		X: c.X + v.dx,
	}
}

func search(
	candidateCoords []Coord, 
	allow_diagonal_lines bool,
) int {
	count := 0
	for i, c0 := range candidateCoords {
		remainingCandidates := candidateCoords[i+1:]
		for _, c1 := range remainingCandidates {
			if !allow_diagonal_lines && c1.Y != c0.Y {
				continue
			}
			if c1.X <= c0.X {
				continue
			}
			if isPartOfSquareFormation(remainingCandidates, c0, c1) {
				count++
			}
		}
	}
	return count
}
func isPartOfSquareFormation(
	candidateCoordsForC2C3 []Coord,
	c0 Coord,
	c1 Coord,
) bool {
	vectorC0C1 := Vector{c1.Y - c0.Y, c1.X - c0.X}
	vectorC0C3 := vectorC0C1.Rotate()
	c3 := c0.ApplyVector(vectorC0C3)
	if !slices.Contains(candidateCoordsForC2C3, c3) {
		return false
	}

	c2 := c3.ApplyVector(vectorC0C1)
	if !slices.Contains(candidateCoordsForC2C3, c2) {
		return false
	}

	return true
}

func getCandidateCoords(grid []string) []Coord {
	var coords []Coord
	for y, line := range grid {
		for x, char := range line {
			if char == '#' {
				coords = append(coords, Coord{y, x})
			}
		}
	}
	return coords
}

func part1() {
	grid := getInput()
	candidateCoords := getCandidateCoords(grid)
	answer := search(candidateCoords, false)
	fmt.Println(answer)
}

func part2() {
	grid := getInput()
	candidateCoords := getCandidateCoords(grid)
	answer := search(candidateCoords, true)
	fmt.Println(answer)
}