package main

import (
	. "advent-of-go"
	"fmt"
)

func main() {
	var lines = ReadLines("day11", "input.txt")
	solvePart1(lines)
	testSamplesPart1()
	printSolution(solvePart1(lines))
}
func testSamplesPart1() {
	testPart1(ReadLines("day11", "sample.txt"), 3545)
	println("testSamplesPart1 ok!")
}

func testPart1(sampleLines []string, expected int) {
	solution := solvePart1(sampleLines)
	if solution != expected {
		panic(fmt.Sprintf("expected %d but got %d", expected, solution))
	}
}

func printSolution(partSolution interface{}) {
	println("Part solution! ", partSolution)
}

func solvePart1(lines []string) interface{} {
	return 0 // TODO
}
