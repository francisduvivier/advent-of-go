package main

import (
	. "advent-of-go"
	"fmt"
	"regexp"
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
	CanRun(valueMap map[string]RowCol, offsetMap map[string]RowCol) bool
	Apply(valueMap map[string]RowCol, offsetMap map[string]RowCol) bool
}

func (cmd Command) CanRun(valueMap map[string]RowCol, offsetMap map[string]RowCol) bool {
	dependenciesMet := true
	for _, dep := range cmd.dependencies {
		_, depMet := valueMap[dep]
		if !depMet {
			dependenciesMet = false
		}
	}
	if cmd.diffDependency != "" {
		_, diffFound := offsetMap[cmd.diffDependency]
		if !diffFound {
			dependenciesMet = false
		}

	}
	return dependenciesMet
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
		return
	case MID:
		dep0 := valueMap[cmd.dependencies[0]]
		dep1 := valueMap[cmd.dependencies[1]]
		valueMap[cmd.target] = RowCol{dep0.row + (dep1.row-dep0.row)/2, dep0.col + (dep1.col-dep0.col)/2}
		return
	case MOVE:
		dep := valueMap[cmd.dependencies[0]]
		valueMap[cmd.target] = RowCol{dep.row + cmd.value.row, dep.col + cmd.value.col}
		return
	case EXTEND:
		dep0 := valueMap[cmd.dependencies[0]]
		dep1 := valueMap[cmd.dependencies[1]]
		valueMap[cmd.target] = RowCol{dep1.row + dep1.row - dep0.row, dep1.col + dep1.col - dep0.col}
	}
}

type CommandType = int

const (
	MID    CommandType = iota
	EXTEND CommandType = iota
	MOVE
	PLACE
)

type Command struct {
	typ            CommandType
	target         string
	value          RowCol
	dependencies   []string
	diffDependency string
}

func solvePart1(lines []string, searchKey string) string {
	commands := parseInput(lines)
	newQueue := commands
	solMap := make(map[string]RowCol)
	offsetMap := make(map[string]RowCol)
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
			if cmd.CanRun(solMap, offsetMap) {
				cmd.Apply(solMap, offsetMap)
			} else {
				newQueue = append(newQueue, cmd)
			}
		}
		_, shovelFound = solMap[searchKey]
	}
	shovelCoords := solMap[searchKey]
	return present(shovelCoords)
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
