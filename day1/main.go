package main

import (
	"advent-of-go"
	"fmt"
	"maps"
	"slices"
	"sort"
	"strconv"
	"strings"
)

func main() {
	data := advent_of_go.ReadInput("day1", "input.txt")

	msplit := strings.Split(data, "\n")

	var numberMap map[string]int
	numberMap = make(map[string]int)
	for i := 0; i < len(msplit); i++ {
		el := msplit[i]
		val, ok := numberMap[el]
		if ok {
			numberMap[el] = val + 1
		} else {
			numberMap[el] = 1
		}

	}
	keys := maps.Keys(numberMap)
	sortedKeys := doSort(slices.Collect(keys), numberMap)
	fmt.Printf("%s\n", sortedKeys[:3])
	fmt.Printf("solution: %d\n", toInt(sortedKeys[0])*toInt(sortedKeys[1])*toInt(sortedKeys[2]))

}

func toInt(s string) int {
	n, err := strconv.Atoi(s)
	if err != nil {
		panic(err)
	}
	return n
}

func doSort(keys []string, numberMap map[string]int) []string {

	sort.Slice(keys, func(i, j int) bool {
		return numberMap[keys[i]] < numberMap[keys[j]]
	})
	return keys
}
