package main

import (
	. "advent-of-go"
	"fmt"
)

const DAY = "day7"

func main() {

	lines := ReadLines(DAY, "input.txt")
	fmt.Printf("input has %dx%d size \n", len(lines), len(lines[0]))

	testPart1(ReadLines(DAY, "sample.txt"), "12,22")

	part1Solution := solvePart1(lines)
	fmt.Printf("Part 2: solution is %s\n", part1Solution)

}

func testPart1(sampleLines []string, expected string) {
	solution := solvePart1(sampleLines)
	if solution != expected {
		panic(fmt.Sprintf("Part 2 expected %s but got %s", expected, solution))
	}
	fmt.Printf("Part 2 Sample passed! solution is %s\n", solution)
}

func solvePart1(lines []string) string {
	opMap := parseInput(lines)
	// TODO
}
