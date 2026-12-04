package main

import (
	. "advent-of-go"
	"fmt"
	"regexp"
	"strconv"
	"strings"
)

const DAY = "day4"

func main() {
	testSamplesPart1()

	lines := ReadLines(DAY, "input.txt")
	fmt.Printf("input has %dx%d size \n", len(lines), len(lines[0]))

	part1Solution := solvePart1(lines)
	fmt.Printf("Part 1: total squares is %d\n", part1Solution)

	testSamplesPart2()

	part2Solution := solvePart2(lines)
	fmt.Printf("Part 2: total squares is %d\n", part2Solution)
}

func testSamplesPart2() {

}
func testSamplesPart1() {
	testPart1(ReadLines(DAY, "sample.txt"), 16)
}

func testPart1(sampleLines []string, expected int) {
	solution := solvePart1(sampleLines)
	if solution != expected {
		panic(fmt.Sprintf("expected %d but got %d", expected, solution))
	}
}

func testPart2(data string, result int) {
	part2TestSol := solvePart2(strings.Split(data, "\n"))
	if part2TestSol != result {
		panic(fmt.Sprintf("Part 2 Sample expected %d, but got %d\n", result, part2TestSol))
	}
}

func solvePart1(lines []string) int {
	sol := 0
	for _, line := range lines {
		matcherLength := findMinMatcherLength(line)
		fmt.Printf("\nLine %d matcher length is %d\n\n", line, matcherLength)
		sol += matcherLength
	}
	return sol
}

func findMinMatcherLength(line string) int {
	for matchLength := 1; matchLength <= len(line); matchLength++ {
		if checkLen(matchLength, line) {
			return matchLength
		}
	}
	panic("should not happen")
}

func checkLen(size int, line string) bool {
	// ro?ro?r?g
	firstMatcher, nextMatcher := makeMatchers(size, line)
	fullMatcher := firstMatcher
	rest := len(line) % size
	for currLen := size * 2; currLen <= len(line); currLen += size {
		fullMatcher = fullMatcher + nextMatcher
	}
	if rest != 0 {
		_, nextMatcherPart := makeMatchers(rest, line)
		fullMatcher = fullMatcher + nextMatcherPart
	}

	fmt.Printf("First matcher [%d] is %s\n", size, firstMatcher)
	fmt.Printf("nextMatcher matcher [%d] is %s\n", size, nextMatcher)
	fmt.Printf("fullMatcher matcher [%d] is %s\n", size, fullMatcher)
	return regexp.MustCompile("^" + fullMatcher + "$").MatchString(line)
}

func makeMatchers(size int, line string) (string, string) {
	linePart := line[:size]
	firstMatcher := strings.ReplaceAll(linePart, "?", "(.)")
	firstMatcher = regexp.MustCompile("([^.()])").ReplaceAllString(firstMatcher, "(${1}|[?])")
	nextMatcher := makeNextMatcher(firstMatcher, linePart)
	return firstMatcher, nextMatcher
}

func makeNextMatcher(firstMatcher string, part string) string {
	nextMatcher := firstMatcher
	for i := 0; i < len(part); i++ {
		if part[i] == '?' {
			nextMatcher = strings.Replace(nextMatcher, "(.)", "${"+strconv.Itoa(i+1)+"}", 1)
		}
	}
	return nextMatcher
}

func solvePart2(lines []string) int {
	sol := 0
	return sol
}
