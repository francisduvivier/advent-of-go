package main

import (
	. "advent-of-go"
	"fmt"
	"strings"
)

func main() {
	var lines = ReadLines("day9", "input.txt")
	testSamplesPart1()
	solvePart1(lines)
	printSolution(solvePart1(lines))
}
func testSamplesPart1() {
	priceTestSample := strings.Split(`F-7
|#|
L-J`, "\n")

	samplePrice := calcPrice(linesToGrid(priceTestSample))
	if samplePrice != 50104 {
		panic("calcPrice not working")
	}
	testPart1(ReadLines("day9", "sample0.txt"), 290521)
	testPart1(ReadLines("day9", "sample.txt"), 1853455)
	println("testSamplesPart1 ok!")
}

func testPart1(sampleLines []string, expected int) {
	solution := solvePart1(sampleLines)
	if solution != expected {
		panic(fmt.Sprintf("expected %d but got %d", expected, solution))
	}
}

func printSolution(partSolution int) {
	println("Part solution! ", ToStr(partSolution))
}

type DIR int

const (
	UP DIR = iota
	RIGHT
	DOWN
	LEFT
)

type RowCol struct {
	row int
	col int
}

func getOffset(dir DIR) RowCol {
	switch dir {
	case UP:
		return RowCol{-1, 0}
	case RIGHT:
		return RowCol{0, 1}
	case DOWN:
		return RowCol{1, 0}
	case LEFT:
		return RowCol{0, -1}
	default:
		panic("invalid dir given")
	}
}

func getOther(point RowCol, dir DIR, grid [][]byte) uint8 {
	offset := getOffset(dir)
	row := point.row + offset.row
	col := point.col + offset.col
	return getValue(RowCol{row, col}, grid)
}

func tryInfer(point RowCol, lines [][]byte) uint8 {
	up, right, down, left := getSurroundings(point, lines)
	mustGoUp := up == '|' || up == 'F' || up == '7'
	canGoUp := up == '.' || mustGoUp
	mustGoDown := down == '|' || down == 'J' || down == 'L'
	canGoDown := down == '.' || mustGoDown
	mustGoLeft := left == '-' || left == 'F' || left == 'L'
	canGoLeft := left == '.' || mustGoLeft
	mustGoRight := right == '-' || right == '7' || right == 'J'
	canGoRight := right == '.' || mustGoRight
	options := 0
	if !canGoUp {
		if !canGoLeft {
			return 'F'
		}
		if !canGoRight {
			return '7'
		}
		if !canGoDown {
			return '-'
		}
	} else {
		options++
	}
	if !canGoDown {
		if !canGoLeft {
			return 'L'
		}
		if !canGoRight {
			return 'J'
		}
	} else {
		options++
	}
	if !canGoLeft {
		if !canGoRight {
			return '|'
		}
	} else {
		options++
	}
	if canGoRight {
		options++
	}
	if options < 2 {
		return '#'
	}
	if mustGoUp {
		if mustGoLeft {
			return 'J'
		}
		if mustGoRight {
			return 'L'
		}
		if mustGoDown {
			return '|'
		}
	}
	if mustGoDown {
		if mustGoLeft {
			return '7'
		}
		if mustGoRight {
			return 'F'
		}
	}
	if mustGoLeft {
		if mustGoRight {
			return '-'
		}
	}
	return getValue(point, lines)
}

func getValue(p RowCol, lines [][]byte) uint8 {
	if p.row >= 0 && len(lines) > p.row && p.col >= 0 && len(lines[p.row]) > p.col {
		return lines[p.row][p.col]
	}
	return 0
}

func getSurroundings(point RowCol, lines [][]byte) (uint8, uint8, uint8, uint8) {
	up := getOther(point, UP, lines)
	right := getOther(point, RIGHT, lines)
	down := getOther(point, DOWN, lines)
	left := getOther(point, LEFT, lines)
	return up, right, down, left
}

func solvePart1(lines []string) int {
	grid := linesToGrid(lines)
	newQueue := getPoints(grid)
	queue := make([]RowCol, 0)
	for len(newQueue) != len(queue) {
		queue = newQueue
		newQueue = make([]RowCol, 0)
		for _, point := range queue {
			if getValue(point, grid) == '.' {
				newValue := tryInfer(point, grid)
				if newValue != '.' {
					grid[point.row][point.col] = newValue
				} else {
					newQueue = append(newQueue, point)
				}
			}
		}
	}

	return calcPrice(grid)
}

func calcPrice(grid [][]byte) int {
	cost := 0
	for _, point := range getPoints(grid) {
		posFactor := 1 + point.row + point.col*1000
		val := getValue(point, grid)
		switch val {
		case '|':
			cost += 2 * posFactor
		case '-':
			cost += 3 * posFactor
		case 'F':
			cost += 5 * posFactor
		case '7':
			cost += 7 * posFactor
		case 'L':
			cost += 11 * posFactor
		case 'J':
			cost += 13 * posFactor
		}
	}
	return cost
}

func getPoints(grid [][]byte) []RowCol {
	points := make([]RowCol, 0)
	for row, _ := range grid {
		for col, _ := range grid[row] {
			points = append(points, RowCol{row, col})
		}
	}
	return points
}

func linesToGrid(lines []string) [][]byte {
	grid := make([][]byte, len(lines))
	for index, _ := range grid {
		grid[index] = []byte(lines[index])
	}
	return grid
}
