package main

import (
	. "advent-of-go"
	"fmt"
	"strconv"
	"strings"
)

const DAY = "day6"

func main() {
	testPart1(ReadLines(DAY, "sample.txt"), "6")

	lines := ReadLines(DAY, "input.txt")
	fmt.Printf("input has %dx%d size \n", len(lines), len(lines[0]))

	part1Solution := solvePart1(lines)
	fmt.Printf("Part 1: solution is %s\n", part1Solution)

	testPart2(ReadLines(DAY, "sample.txt"), map[string][]int{"1": {11, 20}, "2": {10, 22}, "3": {12, 20}}, "7", "12,22")

	part2Solution := solvePart2(lines, map[string][]int{"1": {47, 30}, "2": {29, 59}, "3": {56, 35}}, "2026")
	fmt.Printf("Part 2: solution is %s\n", part2Solution)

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

func testPart2(sampleLines []string, coordMappings map[string][]int, targetId string, expected string) {
	solution := solvePart2(sampleLines, coordMappings, targetId)
	if solution != expected {
		panic(fmt.Sprintf("Part 2 expected %s but got %s", expected, solution))
	}
	fmt.Printf("Part 2 Sample passed! solution is %s\n", solution)
}

func solvePart2(lines []string, coordMappings map[string][]int, targetId string) string {
	connMap := parseConnections(lines)
	_, corners := findSides(connMap)

	// Randomly chosen Original
	topLeftCorner := corners[0]
	topSideStart := connMap[topLeftCorner][0]
	rowCoordMap := make(map[string]int)
	fillSideCostMap(rowCoordMap, connMap, topSideStart)
	leftSideStart := connMap[topLeftCorner][1]
	colCoordMap := make(map[string]int)
	fillSideCostMap(colCoordMap, connMap, leftSideStart)
	return mapCoordinates(targetId, rowCoordMap, colCoordMap, coordMappings) // TODO TODO
}

func mapCoordinates(id string, rowMap map[string]int, colMap map[string]int, mappings map[string][]int) string {
	tRow, rotated := getTransformedCoord(id, mappings, rowMap, false)
	tCol, rotated2 := getTransformedCoord(id, mappings, colMap, false)
	if rotated == rotated2 {
		panic("rotation for row and col not matching")
	}
	if rotated {
		return strconv.Itoa(tCol) + "," + strconv.Itoa(tRow)
	}
	return strconv.Itoa(tRow) + "," + strconv.Itoa(tCol)
}

func getTransformedCoord(id string, mappings map[string][]int, oCoordMap map[string]int, rotated bool) (int, bool) {
	targetCoordMap := make(map[string]int)
	mappedKeys := make([]string, 3)
	i := 0
	for key, rowCol := range mappings {
		mappedKeys[i] = key
		i++
		if rotated {
			targetCoordMap[key] = rowCol[1]

		} else {
			targetCoordMap[key] = rowCol[0]
		}
	}
	tRowDiff1 := targetCoordMap[mappedKeys[1]] - targetCoordMap[mappedKeys[0]]
	oRowDiff1 := oCoordMap[mappedKeys[1]] - oCoordMap[mappedKeys[0]]
	tRowDiff2 := targetCoordMap[mappedKeys[2]] - targetCoordMap[mappedKeys[0]]
	oRowDiff2 := oCoordMap[mappedKeys[2]] - oCoordMap[mappedKeys[0]]
	expectedORowDiff2 := tRowDiff2 * (oRowDiff1 / tRowDiff1)

	if oRowDiff2 != expectedORowDiff2 {
		if rotated {
			panic("getTransformedRow still not working after rotate")
		}
		return getTransformedCoord(id, mappings, oCoordMap, true)
	}

	oRowDiff := oCoordMap[id] - oCoordMap[mappedKeys[0]]
	tRowDiff := oRowDiff * (oRowDiff1 / tRowDiff1)
	tRow := targetCoordMap[mappedKeys[0]] + tRowDiff
	return tRow, rotated
}

func fillSideCostMap(lowestCostToSideMap map[string]int, connMap map[string][]string, sideSeedId string) {
	sides := addConnectedSides(lowestCostToSideMap, connMap, sideSeedId)
	newQueue := sides

	for len(newQueue) > 0 {
		queue := newQueue
		newQueue = make([]string, 0)
		for _, nodeId := range queue {
			//addBetterConnections(newQueue, nodeId, lowestCostToSideMap, connMap)
			nodeCost := lowestCostToSideMap[nodeId]
			for _, otherId := range connMap[nodeId] {
				newConnectionCost := nodeCost + 1
				bestCost, ok := lowestCostToSideMap[otherId]
				if !ok || bestCost > newConnectionCost {
					lowestCostToSideMap[otherId] = newConnectionCost
					newQueue = append(newQueue, otherId)
				}
			}
		}
	}
}

func addConnectedSides(lowestCostToSideMap map[string]int, connMap map[string][]string, seedId string) []string {
	newQueue := []string{seedId}
	lowestCostToSideMap[seedId] = 0
	sides := make([]string, 1)
	sides[0] = seedId
	for len(newQueue) > 0 {
		queue := newQueue
		newQueue = make([]string, 0)
		for _, nodeId := range queue {
			for _, otherId := range connMap[nodeId] {
				_, ok := lowestCostToSideMap[otherId]
				if !ok && len(connMap[otherId]) <= 3 {
					lowestCostToSideMap[otherId] = 0
					sides = append(sides, otherId)
					if len(connMap[otherId]) == 3 {
						newQueue = append(newQueue, otherId)
					}
				}
			}
		}
	}
	return sides
}
