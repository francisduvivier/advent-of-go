package main

import (
	. "advent-of-go"
	"fmt"
)

func main() {
	var lines = ReadLines("day12", "input.txt")
	solvePart1(lines)
	testSamplesPart1()
	printSolution(solvePart1(lines))
}
func testSamplesPart1() {
	testPart(ReadLines("day12", "sample.txt"), solvePart1, 19472200)
	println("testSamplesPart1 ok!")
}

func testPart(sampleLines []string, solver func(lines []string) int, expected int) {
	solution := solver(sampleLines)
	if solution != expected {
		panic(fmt.Sprintf("expected %d but got %d", expected, solution))
	}
}

func printSolution(partSolution int) {
	println("Part solution! ", ToStr(partSolution))
}

func solvePart1(lines []string) int {
	return 0 // TODO
}

type PathCost struct {
	tileName string
	recLevel int
	cost int64
}
shortestPathRec
findShortestPathRec()