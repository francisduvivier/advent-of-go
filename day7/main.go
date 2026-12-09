package main

import (
	. "advent-of-go"
	"fmt"
	"regexp"
	"slices"
	"strings"
)

const DAY = "day7"

func main() {

	lines := ReadLines(DAY, "input.txt")
	fmt.Printf("input has %dx%d size \n", len(lines), len(lines[0]))

	testPart1(ReadLines(DAY, "sample.txt"), "10185,13797")

	part1Solution := solvePart1(lines, "SHOVEL")

	fmt.Printf("Part 1: solution is %s\n", part1Solution)
	part2Solution := solvePart1(lines, "X")
	fmt.Printf("Part 2: solution is %s\n", part2Solution)
}

func testPart1(sampleLines []string, expected string) {
	solution := solvePart1(sampleLines, "SHOVEL")
	if solution != expected {
		panic(fmt.Sprintf("Part 1 expected %s but got %s", expected, solution))
	}
	fmt.Printf("Part 1 Sample passed! solution is %s\n", solution)
}

type Commmander interface {
	CanRun(valueMap map[string]RowCol, offsetMap map[string]RowCol, eqMap map[string][]string) bool
	Apply(valueMap map[string]RowCol, offsetMap map[string]RowCol, eqMap map[string][]string) bool
}

func (cmd Command) CanRun(valueMap map[string]RowCol, offsetMap map[string]RowCol, eqDiffMap map[string][]EqualDiff) bool {
	dependenciesMet := 0
	for _, dep := range cmd.dependencies {
		_, depMet := valueMap[dep]
		if depMet {
			dependenciesMet++
		}
	}

	if cmd.typ == MID || cmd.typ == EXTEND {
		dep0 := cmd.dependencies[0]
		dep1 := cmd.dependencies[1]

		if dependenciesMet < len(cmd.dependencies) {
			eqDiffs_, hasEq_ := eqDiffMap[cmd.target+"-"+dep0]
			otherKeyMap := make(map[string]bool)
			otherKeyMap[dep0] = true
			otherKeyMap[dep1] = true
			if hasEq_ {
				for _, eq := range eqDiffs_ {
					diffParts := strings.Split(eq.key, "-")
					_, diffPart0InMap := valueMap[diffParts[0]]

					if diffPart0InMap && !mapHasKey(otherKeyMap, diffParts[0]) {
						otherKeyMap[diffParts[0]] = true
						dependenciesMet++
					}
					_, diffPart1InMap := valueMap[diffParts[1]]
					if diffPart1InMap && !mapHasKey(otherKeyMap, diffParts[1]) {
						otherKeyMap[diffParts[1]] = true
						dependenciesMet++
					}

				}
			}
			eqDiffs2, hasEq2 := eqDiffMap[cmd.target+"-"+dep1]
			if hasEq2 {
				for _, eq := range eqDiffs2 {
					diffParts := strings.Split(eq.key, "-")
					_, diffPart0InMap := valueMap[diffParts[0]]
					if diffPart0InMap && !mapHasKey(otherKeyMap, diffParts[0]) {
						otherKeyMap[diffParts[0]] = true
						dependenciesMet++
					}
					_, diffPart1InMap := valueMap[diffParts[1]]
					if diffPart1InMap && !mapHasKey(otherKeyMap, diffParts[1]) {
						otherKeyMap[diffParts[1]] = true
						dependenciesMet++
					}
				}
			}
			eqDiffs3, hasEq3 := eqDiffMap[dep0+"-"+dep1]
			if hasEq3 {
				for _, eq := range eqDiffs3 {
					diffParts := strings.Split(eq.key, "-")
					_, diffPart0InMap := valueMap[diffParts[0]]
					if diffPart0InMap && !mapHasKey(otherKeyMap, diffParts[0]) {
						otherKeyMap[diffParts[0]] = true
						dependenciesMet++
					}
					_, diffPart1InMap := valueMap[diffParts[1]]
					if diffPart1InMap && !mapHasKey(otherKeyMap, diffParts[1]) {
						otherKeyMap[diffParts[1]] = true
						dependenciesMet++
					}
				}
			}
		}

		if dependenciesMet == 1 {
			_, dep0Met := valueMap[dep0]
			if !dep0Met {
				diffDependency := cmd.target + "-" + dep0 // only this diff needs to be checked, others automatically will be resolved anyways
				_, eqDiffFound := findDiff(eqDiffMap, offsetMap, diffDependency)
				if eqDiffFound {
					dependenciesMet++
				}
			} else {
				diffDependency := cmd.target + "-" + dep1 // only this diff needs to be checked, others automatically will be resolved anyways
				_, diffFound := offsetMap[diffDependency]
				if diffFound {
					dependenciesMet++
				}
			}
		}
	}

	return dependenciesMet >= len(cmd.dependencies)
}

func mapHasKey(keyMap map[string]bool, s string) bool {
	_, found := keyMap[s]
	return found
}

func findDiff(eqDiffMap map[string][]EqualDiff, offsetMap map[string]RowCol, diffDependency string) (RowCol, bool) {
	diff, diffFound := offsetMap[diffDependency]
	if diffFound {
		return diff, true
	}
	for _, eqDiff := range eqDiffMap[diffDependency] {
		value, eqDiffFound := offsetMap[eqDiff.key]
		if eqDiffFound {
			return applyEqualDiff(value, eqDiff), true
		}
	}
	return RowCol{}, false
}

func applyEqualDiff(value RowCol, eqDiff EqualDiff) RowCol {
	return RowCol{(value.row * eqDiff.multiplier) / eqDiff.divider, (value.col * eqDiff.multiplier) / eqDiff.divider}
}

type RowCol struct {
	row int
	col int
}

func (cmd Command) Apply(valueMap map[string]RowCol, offsetMap map[string]RowCol, eqDiffMap map[string][]EqualDiff) bool {
	if !cmd.CanRun(valueMap, offsetMap, eqDiffMap) {
		return false
	}
	switch cmd.typ {
	case PLACE:
		valueMap[cmd.target] = cmd.value
		break
	case MOVE:
		dep := valueMap[cmd.dependencies[0]]
		valueMap[cmd.target] = RowCol{dep.row + cmd.value.row, dep.col + cmd.value.col}
		break
	case MID:
		dep0 := cmd.dependencies[0]
		dep0Val, dep0Met := valueMap[dep0]
		dep1 := cmd.dependencies[1]
		dep1Val, dep1Met := valueMap[dep1]
		if !dep0Met {
			if !dep1Met {
				panic("work to do here")
			}
			targetMinD0, found := findDiff(eqDiffMap, offsetMap, cmd.target+"-"+dep0)
			if !found {
				panic("work to do here")
			}
			valueMap[cmd.target] = RowCol{dep1Val.row - targetMinD0.row, dep1Val.col - targetMinD0.col}
		} else {
			if !dep1Met {
				targetMinD1, found := findDiff(eqDiffMap, offsetMap, cmd.target+"-"+dep1)
				if !found {
					panic("work to do here")
				}
				valueMap[cmd.target] = RowCol{dep0Val.row - targetMinD1.row, dep0Val.col - targetMinD1.col}
			} else {
				valueMap[cmd.target] = RowCol{dep0Val.row + (dep1Val.row-dep0Val.row)/2, dep0Val.col + (dep1Val.col-dep0Val.col)/2}
			}
		}
		break
	case EXTEND:
		dep0 := cmd.dependencies[0]
		dep0Val, dep0Met := valueMap[dep0]
		dep1 := cmd.dependencies[1]
		dep1Val, dep1Met := valueMap[dep1]
		if !dep0Met {
			// TODO
			targetMinD0 := offsetMap[cmd.target+"-"+dep0]
			valueMap[cmd.target] = RowCol{dep1Val.row - targetMinD0.row, dep1Val.col - targetMinD0.col}
			//return false
		} else {
			if !dep1Met {
				// TODO
				targetMinD1 := offsetMap[cmd.target+"-"+dep1]
				valueMap[cmd.target] = RowCol{dep0Val.row - targetMinD1.row, dep0Val.col - targetMinD1.col}
				//return false
			} else {
				valueMap[cmd.target] = RowCol{dep1Val.row + dep1Val.row - dep0Val.row, dep1Val.col + dep1Val.col - dep0Val.col}
			}
		}
	}
	_, added := valueMap[cmd.target]
	if !added {
		panic("should not happen")
	}
	for eqDiffKey, _ := range eqDiffMap {
		eqDiffParts := strings.Split(eqDiffKey, "-")
		if eqDiffParts[0] == cmd.target && hasKey(valueMap, eqDiffParts[1]) && !hasKey(offsetMap, eqDiffKey) {
			offsetMap[eqDiffKey] = diffRowCol(valueMap[eqDiffParts[0]], valueMap[eqDiffParts[1]])
		}
		if eqDiffParts[1] == cmd.target && hasKey(valueMap, eqDiffParts[0]) && !hasKey(offsetMap, eqDiffKey) {
			offsetMap[eqDiffKey] = diffRowCol(valueMap[eqDiffParts[0]], valueMap[eqDiffParts[1]])
		}
	}
	return true
}

func diffRowCol(rc1 RowCol, rc2 RowCol) RowCol {
	return RowCol{rc1.row - rc2.row, rc1.col - rc2.col}
}

func hasKey(valueMap map[string]RowCol, s string) bool {
	_, hasKey := valueMap[s]
	return hasKey
}

type CommandType = int

const (
	MID CommandType = iota
	EXTEND
	MOVE
	PLACE
)

type Command struct {
	typ          CommandType
	target       string
	value        RowCol
	dependencies []string
}

func solvePart1(lines []string, searchKey string) string {
	commands := parseInput(lines)

	eqMap := resolveEquals(commands)
	for len(eqMap) > 1 || len(eqMap["X"]) > 0 {
		for master, equalKeys := range eqMap {
			if len(equalKeys) > 0 {
				for _, otherKey := range equalKeys {
					for i, cmd := range commands {
						if replaceInCommand(&cmd, otherKey, master) {
							fmt.Printf("replaced %s with %s in type %d in command[%d]\n", otherKey, master, cmd.typ, i)
						}
						commands[i] = cmd
					}
				}
			}
		}
		eqMap = resolveEquals(commands)
	}
	newQueue := commands
	solMap := make(map[string]RowCol)
	offsetMap := make(map[string]RowCol)
	eqDiffMap := makeEQDiffMap(commands)
	for _, cmd := range commands {
		if cmd.typ == MOVE {
			offsetMap[cmd.target+"-"+cmd.dependencies[0]] = cmd.value
			offsetMap[cmd.dependencies[0]+"-"+cmd.target] = RowCol{-cmd.value.row, -cmd.value.col}
		}
	}
	_, shovelFound := solMap[searchKey]
	loops := 0
	fmt.Printf("start looping for %d commands\n", len(commands))
	for len(newQueue) > 0 && !shovelFound {
		loops++
		if loops%10 == 0 {
			fmt.Printf("loop %d/%d\n queue(%d)", loops, len(commands), len(newQueue))
		}
		if loops > len(commands) {
			panic("amount of loops higher than amount of commands")
		}
		queue := newQueue
		newQueue = make([]Command, 0)
		for _, cmd := range queue {
			if !cmd.Apply(solMap, offsetMap, eqDiffMap) {
				newQueue = append(newQueue, cmd)
			}
		}
		_, shovelFound = solMap[searchKey]
	}
	shovelCoords := solMap[searchKey]
	return present(shovelCoords)
}

type EqualDiff struct {
	key        string
	multiplier int
	divider    int
}

func makeEQDiffMap(commands []Command) map[string][]EqualDiff {
	eqDiffMap := make(map[string][]EqualDiff)
	for _, cmd := range commands {
		if cmd.typ == MID {
			addDiffs(cmd, eqDiffMap, false)
			addDiffs(cmd, eqDiffMap, true)
		}
	}
	return eqDiffMap
}

func addDiffs(cmd Command, eqDiffMap map[string][]EqualDiff, swapped bool) {
	midVal := cmd.target
	outer1 := cmd.dependencies[0]
	outer2 := cmd.dependencies[1]
	if swapped {
		outer1 = cmd.dependencies[1]
		outer2 = cmd.dependencies[0]
	}
	addToListInEqMap(eqDiffMap, midVal+"-"+outer1, EqualDiff{outer2 + "-" + midVal, 1, 1})
	addToListInEqMap(eqDiffMap, outer2+"-"+midVal, EqualDiff{midVal + "-" + outer1, 1, 1})
	addToListInEqMap(eqDiffMap, outer2+"-"+outer1, EqualDiff{midVal + "-" + outer1, 2, 1})
	addToListInEqMap(eqDiffMap, midVal+"-"+outer1, EqualDiff{outer2 + "-" + outer1, 1, 2})
	addToListInEqMap(eqDiffMap, outer2+"-"+outer1, EqualDiff{outer2 + "-" + midVal, 2, 1})
	addToListInEqMap(eqDiffMap, outer2+"-"+midVal, EqualDiff{outer2 + "-" + outer1, 1, 2})
	for _, other := range eqDiffMap[midVal+"-"+outer2] {
		addToListInEqMap(eqDiffMap, outer1+"-"+midVal, other)
	}
	for _, other := range eqDiffMap[midVal+"-"+outer1] {
		addToListInEqMap(eqDiffMap, outer2+"-"+midVal, other)
	}
}

func resolveEquals(commands []Command) map[string][]string {
	eqMap1 := make(map[string][]string)
	for _, cmd := range commands {
		if cmd.typ == MID {
			addToListInMap(eqMap1, cmd.dependencies[1]+"-"+cmd.dependencies[0], cmd.target)
			addToListInMap(eqMap1, cmd.dependencies[0]+"-"+cmd.dependencies[1], cmd.target)
		}
		if cmd.typ == MOVE {
			addToListInMap(eqMap1, cmd.dependencies[0]+"-"+ToStr(cmd.value.row)+","+ToStr(cmd.value.col), cmd.target)
		}
	}
	eqMap := make(map[string][]string)
	eqMap["X"] = make([]string, 0)
	mapped := make(map[string]string)
	for _, equalKeys := range eqMap1 {
		for _, someKey := range equalKeys {
			mappedSomeKey, isSomeKeyMapped := mapped[someKey]
			if isSomeKeyMapped {
				someKey = mappedSomeKey
			}
			for _, otherKey := range equalKeys {
				mappedOtherKey, isMapped := mapped[otherKey]
				if isMapped {
					otherKey = mappedOtherKey
				}
				if otherKey != someKey {
					_, otherInMap := eqMap[otherKey]
					if !otherInMap {
						addToListInMap(eqMap, someKey, otherKey)
						mapped[otherKey] = someKey
					} else {
						addToListInMap(eqMap, otherKey, someKey)
						mapped[someKey] = otherKey
						_, someInMap := eqMap[someKey]
						if someInMap {
							for _, someEqKey := range eqMap[someKey] {
								addToListInMap(eqMap, otherKey, someEqKey)
							}
							delete(eqMap, someKey)

						}
					}
				}
			}
		}
	}
	return eqMap
}

func replaceInCommand(cmd *Command, oldKey string, newKey string) bool {
	replaced := false
	if cmd.target == oldKey {
		cmd.target = newKey
		replaced = true
	}
	depIndex := slices.Index(cmd.dependencies, oldKey)
	if depIndex != -1 {
		cmd.dependencies[depIndex] = newKey
		replaced = true
	}
	return replaced
}

func addToListInMap(someMap map[string][]string, mapKey string, valueToAdd string) {
	_, listExists := someMap[mapKey]
	if !listExists {
		someMap[mapKey] = make([]string, 0)
	}
	if slices.Index(someMap[mapKey], valueToAdd) == -1 {
		someMap[mapKey] = append(someMap[mapKey], valueToAdd)
	}
}

func addToListInEqMap(someMap map[string][]EqualDiff, mapKey string, valueToAdd EqualDiff) {
	_, listExists := someMap[mapKey]
	if !listExists {
		someMap[mapKey] = make([]EqualDiff, 0)
	}
	if slices.Index(someMap[mapKey], valueToAdd) == -1 {
		someMap[mapKey] = append(someMap[mapKey], valueToAdd)
	}
}

func present(shovelCoords RowCol) string {
	return ToStr(shovelCoords.row) + "," + ToStr(shovelCoords.col)
}

func parseInput(lines []string) []Command {
	cmds := make([]Command, 0)
	for _, line := range lines {
		cmd := parseLine(line)
		cmds = append(cmds, cmd)
		if cmd.typ == MOVE {
			inverse := Command{
				typ:          MOVE,
				value:        RowCol{-cmd.value.row, -cmd.value.col},
				dependencies: []string{cmd.target}, target: cmd.dependencies[0],
			}
			cmds = append(cmds, inverse)
		}
		if cmd.typ == MID {
			inverse1 := Command{
				typ:          EXTEND,
				target:       cmd.dependencies[1],
				dependencies: []string{cmd.dependencies[0], cmd.target},
			}
			cmds = append(cmds, inverse1)

			inverse2 := Command{
				typ:          EXTEND,
				target:       cmd.dependencies[0],
				dependencies: []string{cmd.dependencies[1], cmd.target},
			}
			cmds = append(cmds, inverse2)
		}
	}
	return cmds
}

func parseLine(line string) Command {
	//A is at 10606,13707
	//B is +17,-161 from A
	//C is -91,+60 from D
	//E is at 10379,13888
	//G is +0,-0 from H
	//SHOVEL is between F and C
	placePattern := regexp.MustCompile(`(\w+) is at (\d+),(\d+)`)
	if placePattern.MatchString(line) {
		result := placePattern.FindStringSubmatch(line)
		return Command{
			typ:    PLACE,
			target: result[1],
			value:  RowCol{ToInt(result[2]), ToInt(result[3])},
		}
	}
	movePattern := regexp.MustCompile(`(\w+) is ([+-]\d+),([+-]\d+) from (\w+)`)
	if movePattern.MatchString(line) {
		result := movePattern.FindStringSubmatch(line)
		return Command{
			typ:          MOVE,
			target:       result[1],
			value:        RowCol{ToInt(result[2]), ToInt(result[3])},
			dependencies: []string{result[4]},
		}
	}
	midPattern := regexp.MustCompile(`(\w+) is between (\w+) and (\w+)`)
	if midPattern.MatchString(line) {
		result := midPattern.FindStringSubmatch(line)
		return Command{
			typ:          MID,
			target:       result[1],
			dependencies: []string{result[2], result[3]},
		}
	}
	panic(fmt.Sprintf("could not parse line %s", line))
}
