package main

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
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
	fmt.Print("Part 1 solution is [%s]\n", solvePart1(readFile("input.txt")))
}

func part1SampleTest(sampleInput string, expected int) {
	fmt.Printf("Solving [%s] Part 1 for [%s]\n", DAY, sampleInput)
	result := solvePart1(sampleInput)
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
