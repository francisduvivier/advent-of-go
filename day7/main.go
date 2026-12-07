package main

import (
	. "advent-of-go"
	"fmt"
	"regexp"
	"slices"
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

func (cmd Command) CanRun(valueMap map[string]RowCol, offsetMap map[string]RowCol) bool {
	dependenciesMet := 0
	for _, dep := range cmd.dependencies {
		_, depMet := valueMap[dep]
		if depMet {
			dependenciesMet++
		}
	}
	if (cmd.typ == MID || cmd.typ == EXTEND) && dependenciesMet == 1 {
		dep0 := cmd.dependencies[0]
		_, dep0Met := valueMap[dep0]
		if !dep0Met {
			diffDependency := cmd.target + "-" + dep0 // only this diff needs to be checked, others automatically will be resolved anyways
			_, diffFound := offsetMap[diffDependency]
			if diffFound {
				dependenciesMet++
			}
		} else {
			dep1 := cmd.dependencies[1]
			diffDependency := cmd.target + "-" + dep1 // only this diff needs to be checked, others automatically will be resolved anyways
			_, diffFound := offsetMap[diffDependency]
			if diffFound {
				dependenciesMet++
			}
		}
	}

	return dependenciesMet >= len(cmd.dependencies)
}

type RowCol struct {
	row int
	col int
}

func (cmd Command) Apply(valueMap map[string]RowCol, offsetMap map[string]RowCol) bool {
	if !cmd.CanRun(valueMap, offsetMap) {
		return false
	}
	switch cmd.typ {
	case PLACE:
		valueMap[cmd.target] = cmd.value
		return true
	case MOVE:
		dep := valueMap[cmd.dependencies[0]]
		valueMap[cmd.target] = RowCol{dep.row + cmd.value.row, dep.col + cmd.value.col}
		return true
	case MID:
		dep0 := cmd.dependencies[0]
		dep0Val, dep0Met := valueMap[dep0]
		dep1 := cmd.dependencies[1]
		dep1Val, dep1Met := valueMap[dep1]
		if !dep0Met {
			targetMinD0 := offsetMap[cmd.target+"-"+dep0]
			valueMap[cmd.target] = RowCol{dep1Val.row - targetMinD0.row, dep1Val.col - targetMinD0.col}
		} else {
			if !dep1Met {
				targetMinD1 := offsetMap[cmd.target+"-"+dep1]
				valueMap[cmd.target] = RowCol{dep0Val.row - targetMinD1.row, dep0Val.col - targetMinD1.col}
			} else {
				valueMap[cmd.target] = RowCol{dep0Val.row + (dep1Val.row-dep0Val.row)/2, dep0Val.col + (dep1Val.col-dep0Val.col)/2}
			}
		}
	case EXTEND:
		dep0 := cmd.dependencies[0]
		dep0Val, dep0Met := valueMap[dep0]
		dep1 := cmd.dependencies[1]
		dep1Val, dep1Met := valueMap[dep1]
		if !dep0Met {
			// TODO
			//targetMinD0 := offsetMap[cmd.target+"-"+dep0]
			//valueMap[cmd.target] = RowCol{dep1Val.row - targetMinD0.row, dep1Val.col - targetMinD0.col}
			return false
		} else {
			if !dep1Met {
				// TODO
				//targetMinD1 := offsetMap[cmd.target+"-"+dep1]
				//valueMap[cmd.target] = RowCol{dep0Val.row - targetMinD1.row, dep0Val.col - targetMinD1.col}
				return false
			} else {
				valueMap[cmd.target] = RowCol{dep1Val.row + dep1Val.row - dep0Val.row, dep1Val.col + dep1Val.col - dep0Val.col}
			}
		}
	}
	_, added := valueMap[cmd.target]
	if !added {
		panic("should not happen")
	}
	return true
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

	for master, equalKeys := range eqMap {
		if len(equalKeys) > 0 {
			for _, otherKey := range equalKeys {
				for _, cmd := range commands {
					replaceInCommand(cmd, otherKey, master)
				}
			}
		}
	}

	newQueue := commands
	solMap := make(map[string]RowCol)
	offsetMap := make(map[string]RowCol)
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
			if !cmd.Apply(solMap, offsetMap) {
				newQueue = append(newQueue, cmd)
			}
		}
		_, shovelFound = solMap[searchKey]
	}
	shovelCoords := solMap[searchKey]
	return present(shovelCoords)
}

func resolveEquals(commands []Command) map[string][]string {
	betweenMap := make(map[string][]string)
	for _, cmd := range commands {
		if cmd.typ == MID {
			addToListInMap(betweenMap, cmd.dependencies[1]+"-"+cmd.dependencies[0], cmd.target)
			addToListInMap(betweenMap, cmd.dependencies[0]+"-"+cmd.dependencies[1], cmd.target)
		}
	}
	eqMap := make(map[string][]string)
	eqMap["X"] = make([]string, 0)
	for _, equalKeys := range betweenMap {
		for _, someKey := range equalKeys {
			for _, otherKey := range equalKeys {
				if otherKey != someKey {
					_, otherInMap := eqMap[otherKey]
					if !otherInMap {
						addToListInMap(eqMap, someKey, otherKey)
					} else {
						addToListInMap(eqMap, otherKey, someKey)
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

func replaceInCommand(cmd Command, oldKey string, newKey string) {
	if cmd.target == oldKey {
		cmd.target = newKey
	}
	depIndex := slices.Index(cmd.dependencies, oldKey)
	if depIndex != -1 {
		cmd.dependencies[depIndex] = newKey
	}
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
