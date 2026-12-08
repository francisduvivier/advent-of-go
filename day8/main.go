package main

import (
	"fmt"
)

const DAY = "day8"

type Input struct {
	seed   string
	start  int
	length int
}

var INPUT = Input{
	"nctkdbwv", 1313, 16,
}

var sample1 = Input{
	"abcde", 60, 8,
}
var sample1Expected = "dceacbed"

func main() {
	tests()

	testPart1(sample1, "dceacbed")

	part1Solution := solvePart1(INPUT)
	fmt.Printf("Part 1 solution %s", part1Solution)

	testPart2(sample1, "dceacbed")

	part2Solution := solvePart2(INPUT)
	fmt.Printf("Part 1 solution %s", part2Solution)

}

func testPart2(input Input, expected string) {

	solution := solvePart2(input)
	if solution != expected {
		panic(fmt.Sprintf("Part 1 expected %s but got %s", expected, solution))
	}
	fmt.Printf("Part 1 Sample passed! solution is %s\n", solution)
}

func tests() {
	if reversed("jos") != "soj" {
		panic("reversed nok")
	}
}

func solvePart1(i Input) string {
	fullString := i.seed
	endIndexExcl := i.start - 1 + i.length
	for i := 0; len(fullString) < endIndexExcl; i++ {
		fullString += reversed(fullString[i : 2*i+1])
	}
	return fullString[i.start-1 : endIndexExcl]
}

func solvePart2(i Input) string {
	fullString := i.seed
	start := i.start + 100000000000000
	endIndexExcl := start - 1 + i.length
	offset := 0
	for offset = 0; len(fullString)+offset < endIndexExcl; offset++ {
		fullString = fullString[1:] + reversed(fullString[0:offset+1])
	}
	return fullString[start-1-offset : endIndexExcl]
}

func reversed(s string) string {
	reversed := ""
	for _, char := range s {
		reversed = string(char) + reversed
	}
	return reversed
}

func testPart1(input Input, expected string) {
	solution := solvePart1(input)
	if solution != expected {
		panic(fmt.Sprintf("Part 1 expected %s but got %s", expected, solution))
	}
	fmt.Printf("Part 1 Sample passed! solution is %s\n", solution)
}
