package advent_of_go

import (
	"os"
	"path/filepath"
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
