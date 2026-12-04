package main

import (
	"fmt"
	"strings"

	"aoc2026/utils"
)


func getInput() []string {
	values, err := utils.ReadLines("day04/input.txt")
	if err != nil {
		panic(err)
	}
	return values
}

func main() {
	part1()
	part2()
}

func part1() {
	barcodes := getInput()
	answer := 0
	for _, barcode := range barcodes {
		pattern := solveBarcode(barcode)
		answer += len(pattern)
	}
	fmt.Println(answer)
}

func part2() {
	barcodes := getInput()
	pattern := solveBarcode(strings.Join(barcodes, ""))
	answer := len(pattern)
	fmt.Println(answer)
}

func solveBarcode(barcode string) string {
	for i := 1; i < len(barcode) + 1; i++ {
		instruction := tryPatternWithLenN(barcode, i)
		if instruction != "" {
			return instruction
		}
		// fmt.Println("Failed to create pattern for", barcode, "with length", i)
	}

	panic("Could not find valid instruction string for " + barcode)
}

func tryPatternWithLenN(barcode string, patternLen int) string {
	validPattern := ""
	for i := 0; i < patternLen; i++ {
		validChar := validateCharAtPatternPos(barcode, patternLen, i)
		if validChar == 0 {
			return ""
		}
		// fmt.Println("Validated position", i, validChar)
		validPattern += string(validChar)
	}
	return validPattern
}

func validateCharAtPatternPos(barcode string, patternLen int, patternPos int) rune {
	runes := []rune(barcode)
	// check all the chars at specific offsets
	// x, x + n, x + 2n, ...
	charAtPosN := '?'
	barcodePos := patternPos
	for barcodePos < len(barcode) {
		// give up at the first sign of conflict
		if charAtPosN != '?' && runes[barcodePos] != '?' && charAtPosN != runes[barcodePos] {
			return 0
		}

		if barcode[barcodePos] != '?' {
			charAtPosN = runes[barcodePos]
		}
		barcodePos += patternLen
	}

	if charAtPosN == '?' {
		return 'r'
	} 
	return charAtPosN
}
