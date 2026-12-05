package advent_of_go

import (
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

func check(e error) {
	if e != nil {
		panic(e)
	}
}

func ReadInput(day string, relPath string) string {
	path := filepath.Join(day, relPath)
	data, err := os.ReadFile(path)
	check(err)
	return string(data)
}

func ReadLines(day string, fileName string) []string {
	data := ReadInput(day, fileName)
	lines := strings.Split(data, "\n")
	return lines
}

func Check(err error) {
	if err != nil {
		panic(err)
	}
}

func ToInt(base8String string) int {
	octalized, err := strconv.Atoi(base8String)
	Check(err)
	return octalized
}
