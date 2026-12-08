package main

import (
	"fmt"
	"math"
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
	fmt.Printf("Part 1 solution %s\n", part1Solution)
	testPart2(sample1, "edebcaac")

	part2Solution := solvePart2(INPUT, 100000000000000)
	fmt.Printf("Part 2 solution %s\n", part2Solution)
}

func testPart2(input Input, expected string) {

	solution := solvePart2(input, 100000000000000)
	if solution != expected {
		panic(fmt.Sprintf("Part 2 expected %s but got %s", expected, solution))
	}
	fmt.Printf("Part 1 Sample passed! solution is %s\n", solution)
}

func tests() {
	if reversed("jos") != "soj" {
		panic("reversed nok")
	}
}

func solvePart1(i Input) string {
	return solvePart2(i, 0)
}

func solvePart2(i Input, salt int) string {
	inputString := i.seed

	var startF = float64(i.start + salt)
	iterationsNeeded := math.Floor(2*math.Sqrt(startF)) + 1
	offset := 0
	iterationsNeededForInput := int(math.Floor(2*math.Sqrt(iterationsNeeded))) + 1
	for offset = 0; offset < iterationsNeededForInput; offset++ {
		inputString += reversed(inputString[offset : 2*offset+1])
	}
	fmt.Println("inputString calculated\n")
	fullLength := len(inputString)
	startIndex := int(startF)
	for offset = offset; fullLength < startIndex+i.length; offset++ {
		fullLength += offset + 1
	}
	chunkOffset := offset
	chunkStartIndex := fullLength - chunkOffset
	if chunkStartIndex > startIndex || fullLength < startIndex+i.length {
		panic("unexected")
	}
	reversedChunk := inputString[chunkOffset : 2*chunkOffset+1]
	indexDiff := startIndex - chunkStartIndex
	print("reversedChunk len", len(reversedChunk))
	reversedStartIndex := chunkOffset - indexDiff
	reversedEndIndex := chunkOffset - indexDiff - i.length
	return reversed(reversedChunk[reversedEndIndex:reversedStartIndex])
	//eaccdebbe
	//dceacbed OK
	//ceacbedeacc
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
