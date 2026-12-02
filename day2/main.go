package main

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
)

func check(e error) {
	if e != nil {
		panic(e)
	}
}

var DAY = "day2"

// TIP <p>To run your code, right-click the code and select <b>Run</b>.</p> <p>Alternatively, click
// the <icon src="AllIcons.Actions.Execute"/> icon in the gutter and select the <b>Run</b> menu item from here.</p>
func main() {
	//input := "input.txt"
	part1SampleTest("obbvb", 16)
	part1SampleTest("roygbv", 11)
	part1SampleTest("vbgyor", 30)
	part1SampleTest("vvvvvv", 35)

	fmt.Printf("Solving [%s] Part 1 for [%s]\n", DAY, "real")
	solution := solvePart1(readFile("input.txt"))
	fmt.Print("Part 1 solution is [%s]\n", solution)
	part2SampleTest("rybryb", 32)

	fmt.Printf("Solving [%s] Part 2 for [%s]\n", DAY, "real")
	solution2 := solvePart2(readFile("input.txt"))
	fmt.Print("Part 2 solution is [%s]\n", solution2)
}

func part1SampleTest(sampleInput string, expected int) {
	fmt.Printf("Solving [%s] Part 1 for [%s]\n", DAY, sampleInput)
	result := solvePart1(sampleInput)
	if result != expected {
		panic(fmt.Sprintf("Should be %d but was %d", expected, result))
	}
}

func part2SampleTest(sampleInput string, expected int) {
	fmt.Printf("Solving [%s] Part 2 for [%s]\n", DAY, sampleInput)
	result := solvePart2(sampleInput)
	if result != expected {
		panic(fmt.Sprintf("Should be %d but was %d", expected, result))
	}
}

func readFile(relPath string) string {
	path := filepath.Join(DAY, relPath)
	data, err := os.ReadFile(path)
	check(err)
	return string(data)
}

func solvePart1(inputString string) int {
	expanded := "oygbv"
	for i := 0; i < len(inputString); i++ {
		expanded += "roygbv"
	}

	charMatcher := regexp.MustCompile("(.)")
	var pattern = "^" + charMatcher.ReplaceAllString(inputString, ".*?${1}")
	fmt.Printf("Pattern is [%s]\n", pattern)
	match := regexp.MustCompile(pattern).FindString(expanded)

	fmt.Printf("match is [%s]\n", match)
	return len(match)
}

var ORDER = "roygbv"

func solvePart2(inputString string) int {
	expanded := ORDER[1:]
	for i := 0; i < len(inputString); i++ {
		expanded += ORDER
	}
	rearrangedInput := deoptimize(inputString)
	charMatcher := regexp.MustCompile("(.)")
	var pattern = "^" + charMatcher.ReplaceAllString(rearrangedInput, ".*?${1}")
	fmt.Printf("Pattern is [%s]\n", pattern)
	match := regexp.MustCompile(pattern).FindString(expanded)

	fmt.Printf("match is [%s]\n", match)
	return len(match)
}

func deoptimize(inputString string) string {
	remaining := inputString
	lastChar := "r"
	deoptimized := ""
	for len(remaining) > 0 {
		remaining, lastChar = extractWorst(remaining, lastChar)
		deoptimized += lastChar
	}
	fmt.Printf("deoptimized [%s]\n", deoptimized)
	return deoptimized
}

func extractWorst(remaining string, lastChar string) (string, string) {
	reversedORDER := "vbgyor"
	for i := 0; i < len(reversedORDER); i++ {
		lastCharIndex := strings.Index(reversedORDER, lastChar)
		candidate := string(reversedORDER[(lastCharIndex+i)%len(reversedORDER)])
		matchIndex := strings.Index(remaining, candidate)
		if matchIndex != -1 {
			return remaining[:matchIndex] + remaining[matchIndex+1:], candidate
		}
	}
	panic("Should not happen, no match found")
}
