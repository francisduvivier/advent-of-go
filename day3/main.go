package main

import (
	advent_of_go "advent-of-go"
	"fmt"
	"strings"
)

func main() {

	data := advent_of_go.ReadInput("day3", "input.txt")
	var lines = strings.Split(data, "\n")
	fmt.Printf("data has %dx%d size \n", len(lines), len(lines[0]))

	part1Solution := solvePart1(lines)
	fmt.Printf("Part 1: total squares is %d\n", part1Solution)

	testSamplesPart2()

	part2Solution := solvePart2(lines)
	fmt.Printf("Part 2: total squares is %d\n", part2Solution)
}

func testSamplesPart2() {
	testPart2(`.#...
....#
.....
#....
...#.`, 1)

	testPart2(`#...#
.....
.....
.....
#...#`, 1)

	testPart2(`#######
#######
#######
#######
#######
#######
#######`, 196)
}

func testPart2(data string, result int) {
	part2TestSol := solvePart2(strings.Split(data, "\n"))
	if part2TestSol != result {
		panic(fmt.Sprintf("expected %d, but got %d\n", result, part2TestSol))
	}
}

func solvePart1(lines []string) int {
	var squares = 0
	for row := 0; row < len(lines[0]); row++ {
		for col := 0; col < len(lines); col++ {
			squares += countSquaresBotRight(row, col, lines)
		}
	}
	return squares
}

func solvePart2(lines []string) int {
	var squares = 0
	for row := 0; row < len(lines[0]); row++ {
		for col := 0; col < len(lines); col++ {
			if lines[row][col] == '#' {
				squares += countRotatedSquaresBotRight(row, col, lines)
			}
		}
	}
	return squares
}

func countRotatedSquaresBotRight(row int, col int, lines []string) int {
	squares := 0
	for rowOffset := 0; rowOffset < len(lines[0]); rowOffset++ {
		for colOffset := 1; colOffset < len(lines); colOffset++ {
			if hasTreesBotRightRotated(row, rowOffset, col, colOffset, lines) {
				squares++
			}
		}
	}
	return squares
}

func hasTreesBotRightRotated(row int, rowOffset int, col int, colOffset int, lines []string) bool {
	rowToCheck := row + rowOffset
	colToCheck := col + colOffset
	return isTree(rowToCheck, colToCheck, lines) && isTree(row+colOffset, col-rowOffset, lines) && isTree(row+rowOffset+colOffset, colToCheck-rowOffset, lines)
}

func isTree(rowToCheck int, colToCheck int, lines []string) bool {
	return rowToCheck >= 0 && rowToCheck < len(lines) && colToCheck >= 0 && colToCheck < len(lines[rowToCheck]) && lines[rowToCheck][colToCheck] == '#'
}

func countSquaresBotRight(row int, col int, lines []string) int {
	if lines[row][col] != '#' {
		return 0
	}
	matches := 0
	for size := 1; size < len(lines)-max(row, col); size++ {

		if hasTreesBotRight(row, col, size, lines) {
			matches++
		}
	}
	return matches
}

func hasTreesBotRight(row int, col int, size int, lines []string) bool {
	return lines[row+size][col+size] == '#' && lines[row][col+size] == '#' && lines[row+size][col] == '#'
}
