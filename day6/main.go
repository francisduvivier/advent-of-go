package main

import (
	. "advent-of-go"
	"fmt"
	"slices"
)

const DAY = "day6"

func main() {
	testPart1(ReadLines(DAY, "sample.txt"), 6)

	lines := ReadLines(DAY, "input.txt")
	fmt.Printf("input has %dx%d size \n", len(lines), len(lines[0]))

	part1Solution := solvePart1(lines)
	fmt.Printf("Part 1: solution is %d\n", part1Solution)

	//testPart2(strings.Split("[9] [*9] [/2] [1->9] [oct] [bksp]", " "), 35332647)
	//
	//part2Solution := solvePart2(lines)
	//fmt.Printf("Part 2: solution is %d\n", part2Solution)

}

func testPart1(sampleLines []string, expected int) {
	solution := solvePart1(sampleLines)
	if solution != expected {
		panic(fmt.Sprintf("Part 1 expected %d but got %d", expected, solution))
	}
	fmt.Printf("Part 1 Sample passed! solution is %d\n", solution)
}

func solvePart1(lines []string) int {
	connMap := parseConnections(lines)
	costMap := make(map[int]map[int]int)
	// plan: rough: 1. find edge nodes, find shortest path to each edge node.
	// choose "start" classify opposite, p1, p2
	// find shortest from opposite to p2.
	//take middle from start to p1 and middle from opposite to p2,
	//find shortest path from middle to middle.
	edgeNodes := findEdgeNodes(connMap)
	start := edgeNodes[0]
	opposite := findOpposite(start, edgeNodes, connMap)
	p1 := edgeNodes[1]
	p2 := edgeNodes[2]
	if p1 == opposite {
		p1 = edgeNodes[3]
	}
	if p2 == opposite {
		p2 = edgeNodes[3]
	}

	left := slices.IndexFunc(edgeNodes)
	// simpler but maybe computationally worse plan: for all nodes, find shortest path to side, take worst,
	//actually not that, bad, from the moment you have shorter path, you can stop

	return 0 // TODO
}

func parseConnections(lines []string) map[int]int {
	connMap := make(map[int]int)
	// TODO
	return connMap
}

func testPart2(sampleLines []string, expected int) {
	solution := solvePart2(sampleLines)
	if solution != expected {
		panic(fmt.Sprintf("Part 2 expected %d but got %d", expected, solution))
	}
	fmt.Printf("Part 2 Sample passed! solution is %d\n", solution)
}

func solvePart2(lines []string) int {

}
