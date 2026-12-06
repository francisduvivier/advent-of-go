package main

import (
	. "advent-of-go"
	"fmt"
	"strings"
)

const DAY = "day6"

func main() {
	testPart1(ReadLines(DAY, "sample.txt"), "6")

	lines := ReadLines(DAY, "input.txt")
	fmt.Printf("input has %dx%d size \n", len(lines), len(lines[0]))

	part1Solution := solvePart1(lines)
	fmt.Printf("Part 1: solution is %s\n", part1Solution)

	//testPart2(strings.Split("[9] [*9] [/2] [1->9] [oct] [bksp]", " "), 35332647)
	//
	//part2Solution := solvePart2(lines)
	//fmt.Printf("Part 2: solution is %d\n", part2Solution)

}

func testPart1(sampleLines []string, expected string) {
	solution := solvePart1(sampleLines)
	if solution != expected {
		panic(fmt.Sprintf("Part 1 expected %d but got %d", expected, solution))
	}
	fmt.Printf("Part 1 Sample passed! solution is %s\n", solution)
}

func solvePart1(lines []string) string {
	connMap := parseConnections(lines)
	lowestCostToSideMap := make(map[string]int)

	// simpler but maybe computationally worse plan: for all nodes, find shortest path to side, take worst,
	//actually not that, bad, from the moment you have shorter path, you can stop
	fillCostMap(lowestCostToSideMap, connMap)

	return findKeyForMaxValue(lowestCostToSideMap)
}

func fillCostMap(lowestCostToSideMap map[string]int, connMap map[string][]string) {
	sides, corners := findSides(connMap)
	addAllValue(lowestCostToSideMap, sides, 0)
	addAllValue(lowestCostToSideMap, corners, 0)
	newQueue := sides

	for len(newQueue) > 0 {
		queue := newQueue
		newQueue = make([]string, 0)
		for _, nodeId := range queue {
			//addBetterConnections(newQueue, nodeId, lowestCostToSideMap, connMap)
			nodeCost := lowestCostToSideMap[nodeId]
			for _, connection := range connMap[nodeId] {
				newConnectionCost := nodeCost + 1
				bestCost, ok := lowestCostToSideMap[connection]
				if !ok || bestCost > newConnectionCost {
					lowestCostToSideMap[connection] = newConnectionCost
					newQueue = append(newQueue, connection)
				}
			}
		}
	}
}

func addAll(destination map[string]int, source map[string]int) {
	for option, val := range source {
		destination[option] = val
	}
}
func addAllValue(destination map[string]int, source []string, val int) {
	for _, key := range source {
		destination[key] = val
	}
}

func findSides(connMap map[string][]string) ([]string, []string) {
	sides := make([]string, 0)
	corners := make([]string, 0)
	for key, val := range connMap {
		if len(val) == 3 {
			sides = append(sides, key)
		}
		if len(val) == 2 {
			corners = append(corners, key)
		}
	}
	return sides, corners
}

func findKeyForMaxValue(costMap map[string]int) string {
	maxVal := 0
	maxKey := ""
	for key, val := range costMap {
		if val > maxVal {
			maxVal = val
			maxKey = key
		}
	}
	return maxKey
}

func parseConnections(lines []string) map[string][]string {
	connMap := make(map[string][]string)
	for _, line := range lines {
		parts := strings.Split(line, "-")
		connId := parts[0]
		_, ok := connMap[connId]
		if !ok {
			connMap[connId] = make([]string, 0)
		}
		connections := strings.Split(parts[1], ",")
		for _, otherIdStr := range connections {
			otherId := otherIdStr
			_, ok := connMap[otherId]
			if !ok {
				connMap[otherId] = make([]string, 0)
			}
			connMap[otherId] = append(connMap[otherId], connId)
			connMap[connId] = append(connMap[connId], otherId)
		}
	}
	return connMap
}

func testPart2(sampleLines []string, expected int) {
	solution := solvePart2(sampleLines)
	if solution != expected {
		panic(fmt.Sprintf("Part 2 expected %s but got %s", expected, solution))
	}
	fmt.Printf("Part 2 Sample passed! solution is %d\n", solution)
}

func solvePart2(lines []string) int {
	return 0
}
