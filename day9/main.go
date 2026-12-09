package main

import (
	. "advent-of-go"
	"fmt"
	"slices"
	"strings"
)

func main() {
	var lines = ReadLines("day9", "input.txt")
	//testSamplesPart1()
	//solvePart1(lines)
	//printSolution(solvePart1(lines))

	testPart2(ReadLines("day9", "sample0.txt"), 662985)
	testPart2(ReadLines("day9", "sample.txt"), 2663193)
	printSolution(solvePart2(lines))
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

func testPart2(sampleLines []string, expected int) {
	solution := solvePart2(sampleLines)
	if solution != expected {
		panic(fmt.Sprintf("expected %d but got %d", expected, solution))
	}
	println("Sample solved!", ToStr(expected))
}

type Path = []RowCol

func solvePart2(lines []string) int {
	grid := linesToGrid(lines)
	fillPart1(grid)
	blocks := countBlocks(grid)
	gridSize := len(grid) * len(grid[0])
	pathPiecesNeeded := gridSize - blocks
	firstPathOption := Path{{0, 0}}
	newQueue := []Path{firstPathOption}
	queue := make([]Path, 0)
	for len(newQueue) > 0 {
		queue = newQueue
		newQueue = make([]Path, 0)
		for _, path := range queue {
			if len(path) == pathPiecesNeeded {
				addFullPath(grid, path)
				return calcPrice(grid)
			}

			possibleNextPoints := getPossibleNextPoints(path, grid)
			for _, otherPoint := range possibleNextPoints {
				newPath := append(path, otherPoint)
				newQueue = append(newQueue, newPath)
			}
		}
	}
	panic("no path found")
}

func addFullPath(grid [][]byte, path Path) {
	for index := 1; index < len(path); index++ {
		target := path[index]
		grid[target.row][target.col] = calcVal(path[index-1], target, path[(index+1)%len(path)])
	}
}

func addIncompletePath(grid [][]byte, path Path) {
	for index := 1; index+1 < len(path); index++ {
		target := path[index]
		grid[target.row][target.col] = calcVal(path[index-1], target, path[(index+1)])
	}
}

func calcVal(before RowCol, target RowCol, after RowCol) byte {
	return calcVal_(before, target, after, false)
}
func calcVal_(before RowCol, target RowCol, after RowCol, retry bool) byte {
	beforeUp := getOtherPoint(target, UP) == before
	beforeDown := getOtherPoint(target, DOWN) == before
	beforeRight := getOtherPoint(target, RIGHT) == before
	afterLeft := getOtherPoint(target, LEFT) == after
	afterRight := getOtherPoint(target, RIGHT) == after
	afterDown := getOtherPoint(target, DOWN) == after
	if beforeUp && afterLeft {
		return 'J'
	}
	if beforeUp && afterDown {
		return '|'
	}
	if beforeUp && afterRight {
		return 'L'
	}
	if beforeDown && afterLeft {
		return '7'
	}
	if beforeDown && afterRight {
		return 'F'
	}
	if beforeRight && afterLeft {
		return '-'
	}
	if retry {
		panic("looping")
	}
	return calcVal_(after, target, before, true)
}

func getPossibleNextPoints(path Path, grid_ [][]byte) []RowCol {
	grid := make([][]byte, len(grid_))
	for i, row := range grid_ {
		grid[i] = make([]byte, len(row))
		copy(grid[i], row)
	}
	addIncompletePath(grid, path)
	head := path[len(path)-1]
	headValue := grid[head.row][head.col]
	if headValue != '.' && len(path) > 1 {
		next := calcNext(path[len(path)-2], head, headValue)
		if isInPath(path, next) {
			return []RowCol{}
		}
		return []RowCol{next}
	}
	up, right, down, left := getSurroundingValues(head, grid)
	canGoUp := up == '.' || up == '|' || up == 'F' || up == '7'
	canGoDown := down == '.' || down == '|' || down == 'J' || down == 'L'
	canGoLeft := left == '.' || left == '-' || left == 'F' || left == 'L'
	canGoRight := right == '.' || right == '-' || right == '7' || right == 'J'
	options := make([]RowCol, 0)
	if canGoUp {
		options = append(options, getOtherPoint(head, UP))
	}
	if canGoDown {
		options = append(options, getOtherPoint(head, DOWN))
	}
	if canGoLeft {
		options = append(options, getOtherPoint(head, LEFT))
	}
	if canGoRight {
		options = append(options, getOtherPoint(head, RIGHT))
	}
	optionsNotInPath := make([]RowCol, 0)
	for _, opt := range options {
		if !isInPath(path, opt) {
			optionsNotInPath = append(optionsNotInPath, opt)
		}
	}
	return optionsNotInPath
}

func calcNext(before RowCol, target RowCol, value byte) RowCol {
	for _, nextOpt := range getSurroundingPoints(target) {
		if nextOpt != before && calcVal(before, target, nextOpt) == value {
			return nextOpt
		}
	}
	panic("calcNext fail")
}

func isInPath(path Path, opt RowCol) bool {
	return slices.Contains(path, opt)
}

func countBlocks(grid [][]byte) int {
	blocks := 0
	for _, point := range getPoints(grid) {
		if getValue(point, grid) == '#' {
			blocks++
		}
	}
	return blocks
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

func getOtherValue(point RowCol, dir DIR, grid [][]byte) uint8 {
	rowCol := getOtherPoint(point, dir)
	return getValue(rowCol, grid)
}

func getOtherPoint(point RowCol, dir DIR) RowCol {
	offset := getOffset(dir)
	row := point.row + offset.row
	col := point.col + offset.col
	rowCol := RowCol{row, col}
	return rowCol
}

func tryInfer(point RowCol, lines [][]byte) uint8 {
	up, right, down, left := getSurroundingValues(point, lines)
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

func getSurroundingValues(point RowCol, lines [][]byte) (uint8, uint8, uint8, uint8) {
	up := getOtherValue(point, UP, lines)
	right := getOtherValue(point, RIGHT, lines)
	down := getOtherValue(point, DOWN, lines)
	left := getOtherValue(point, LEFT, lines)
	return up, right, down, left
}

func getSurroundingPoints(point RowCol) []RowCol {
	up := getOtherPoint(point, UP)
	right := getOtherPoint(point, RIGHT)
	down := getOtherPoint(point, DOWN)
	left := getOtherPoint(point, LEFT)
	return []RowCol{up, right, down, left}
}

func solvePart1(lines []string) int {
	grid := linesToGrid(lines)
	fillPart1(grid)
	return calcPrice(grid)
}

func fillPart1(grid [][]byte) {
	newQueue_ := getPoints(grid)
	queue_ := make([]RowCol, 0)
	for len(newQueue_) != len(queue_) {
		queue_ = newQueue_
		newQueue_ = make([]RowCol, 0)
		for _, point := range queue_ {
			if getValue(point, grid) == '.' {
				newValue := tryInfer(point, grid)
				if newValue != '.' {
					grid[point.row][point.col] = newValue
				} else {
					newQueue_ = append(newQueue_, point)
				}
			}
		}
	}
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
