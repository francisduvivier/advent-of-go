package main

import (
	. "advent-of-go"
	"fmt"
	"regexp"
	"strconv"
	"strings"
)

const DAY = "day5"

func main() {
	testSamplesPart1()

	lines := strings.Split(ReadInput(DAY, "input.txt"), " ")
	fmt.Printf("input has %dx%d size \n", len(lines), len(lines[0]))

	part1Solution := solvePart1(lines)
	fmt.Printf("Part 1: total instructions is %d\n", part1Solution)

	testPart2(strings.Split("[9] [*9] [/2] [1->9] [oct] [bksp]", " "), 35332647)

	part2Solution := solvePart2(lines)
	fmt.Printf("Part 2: total instructions is %d\n", part2Solution)

}

func testSamplesPart1() {
	testPart1(strings.Split("[9] [*9] [/2] [1->9] [oct] [bksp]", " "), 4268)
}

func testPart1(sampleLines []string, expected int64) {
	solution := solvePart1(sampleLines)
	if solution != expected {
		panic(fmt.Sprintf("Part 1 expected %d but got %d", expected, solution))
	}
}

func testPart2(sampleLines []string, expected int64) {
	solution := solvePart2(sampleLines)
	if solution != expected {
		panic(fmt.Sprintf("Part 2 expected %d but got %d", expected, solution))
	}
	fmt.Printf("Part 2 Sample passed! total instructions is %d\n", solution)
}

type CommandType int

// [*8] [8] [oct] [/2] [*9] [1->9] [0->9] [bksp] [2]
// [9] [*9] [/2] [1->9] [oct] [bksp]
const (
	MUL = iota
	APPEND
	OCT
	REPLACE
	BKSP
	DIV
	STOP
)

type Command struct {
	typ  CommandType
	val1 int
	val2 int
}

func apply(input int, cmd Command) int {
	switch cmd.typ {
	case MUL:
		return input * cmd.val1
	case APPEND:
		return input*10 + cmd.val1
	case OCT:
		base8String := strconv.FormatInt(int64(input), 8)
		octalized := ToInt(base8String)
		return octalized
	case REPLACE:
		return ToInt(strings.ReplaceAll(ToStr(input), ToStr(cmd.val1), ToStr(cmd.val2))) // TODO could be optimized by making separate class for each command
	case BKSP:
		return input / 10
	case DIV:
		return input / cmd.val1
	case STOP:
		return input // TODO could be optimized by making sure no extra commands are executed
	default:
		panic(fmt.Errorf("unknown command: %d", cmd.typ))
	}
}

func ToStr(input int) string {
	return strconv.Itoa(input)
}

func solvePart1(lines []string) int64 {
	commands := parseCommands(lines)
	var options = make(map[int]bool, 0)
	options[0] = true
	lastOptions := addAllOptionsRec1(options, commands, 3)
	return sumOptions(lastOptions)
}

func solvePart2(lines []string) int64 {
	commands := parseCommands(lines)
	var options = make(map[int]bool, 0)
	options[0] = true
	allOptions := make(map[int]bool, 0)
	addALl(allOptions, options)

	addAllOptionsRec2(allOptions, options, commands)
	return sumOptions(allOptions)
}

func addAllOptionsRec2(allOptions map[int]bool, options map[int]bool, commands []Command) {
	if len(options) == 0 {
		return
	}
	newOptions := make(map[int]bool, 0)
	for i := 0; i < len(commands); i++ {
		for option, _ := range options {
			newOption := apply(option, commands[i])
			if !allOptions[newOption] && newOption < 10000 {
				newOptions[newOption] = true
				allOptions[newOption] = true
			}
		}
	}
	addAllOptionsRec2(allOptions, newOptions, commands)
}

func addALl(options map[int]bool, addOptions map[int]bool) {
	for option, _ := range addOptions {
		options[option] = true
	}
}
func sumOptions(options map[int]bool) int64 {
	var sum int64 = 0
	for val, _ := range options {
		sum += int64(val)
	}
	return sum
}

func addAllOptionsRec1(options map[int]bool, commands []Command, remaining int) map[int]bool {
	if remaining == 0 {
		return options
	}
	newOptions := make(map[int]bool, 0)
	for i := 0; i < len(commands); i++ {
		for option, _ := range options {
			newOption := apply(option, commands[i])
			newOptions[newOption] = true
		}
	}
	return addAllOptionsRec1(newOptions, commands, remaining-1)
}

func parseCommands(lines []string) []Command {
	commands := make([]Command, len(lines))
	for i, line := range lines {
		commands[i] = parseCommand(line)
	}
	return commands
}

func parseCommand(cmdString string) Command {
	// [*8] [8] [oct] [/2] [*9] [1->9] [0->9] [bksp] [2]

	appendPattern := regexp.MustCompile(`\[(\d)]`)
	divPattern := regexp.MustCompile(`\[/(\d)]`)
	mulPattern := regexp.MustCompile(`\[\*(\d)]`)
	octPattern := regexp.MustCompile(`\[oct]`)
	replacePattern := regexp.MustCompile(`\[(\d)->(\d)]`)
	bkspPattern := regexp.MustCompile(`\[bksp]`)
	if appendPattern.MatchString(cmdString) {
		return Command{
			typ:  APPEND,
			val1: ToInt(cmdString[1:2]),
		}
	}
	if divPattern.MatchString(cmdString) {
		return Command{
			typ:  DIV,
			val1: ToInt(cmdString[2:3]),
		}
	}
	if mulPattern.MatchString(cmdString) {
		return Command{
			typ:  MUL,
			val1: ToInt(cmdString[2:3]),
		}
	}
	if octPattern.MatchString(cmdString) {
		return Command{
			typ: OCT,
		}
	}
	if bkspPattern.MatchString(cmdString) {
		return Command{
			typ: BKSP,
		}
	}
	if replacePattern.MatchString(cmdString) {
		return Command{
			typ:  REPLACE,
			val1: ToInt(cmdString[1:2]),
			val2: ToInt(cmdString[4:5]),
		}
	}
	panic("parseCommand failed, no match")
}

func Name(cmd Command) string {
	switch cmd.typ {
	case MUL:
		return "MUL"
	case APPEND:
		return "APPEND"
	case OCT:
		return "OCT"
	case REPLACE:
		return "REPLACE"
	case BKSP:
		return "BKSP"
	case DIV:
		return "DIV"
	case STOP:
		return "STOP"
	default:
		panic(fmt.Errorf("unknown command: %d", cmd.typ))
	}
}
