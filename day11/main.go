package main

import (
	. "advent-of-go"
	"fmt"
	"strings"
)

func main() {
	var lines = ReadLines("day11", "input.txt")
	solvePart1(lines)
	testSamplesPart1()
	printSolution(solvePart1(lines))
}
func testSamplesPart1() {
	testPart1(ReadLines("day11", "sample.txt"), 3545)
	println("testSamplesPart1 ok!")
}

func testPart1(sampleLines []string, expected int) {
	if (lineToOp("acc = -112344243972857 - acc if acc < -56315680381979") != Op{
		-1,
		-112344243972857,
		-1,
		-56315680381979,
	}) {
		panic("lineToOp issue")
	}

	if (lineToOp("acc = acc + 930") != Op{
		1,
		930,
		0,
		0,
	}) {
		panic("lineToOp issue")
	}
	if lineToOp("acc = acc + 930").apply(30) != 960 {
		panic("apply not working 1")
	}
	if lineToOp("acc = -112344243972857 - acc if acc < -56315680381979").apply(-56315680381979+1) != -56315680381979+1 {
		panic("apply not working 2")
	}
	if lineToOp("acc = -112344243972857 - acc if acc < -56315680381979").apply(-56315680381979-1) != -112344243972857-(-56315680381979-1) {
		panic("apply not working 3")
	}
	solution := solvePart1(sampleLines)
	if solution != expected {
		panic(fmt.Sprintf("expected %d but got %d", expected, solution))
	}
}

func printSolution(partSolution int) {
	println("Part solution! ", ToStr(partSolution))
}

type Op struct {
	sign    int8
	val     int
	ifSign  int8
	ifOther int
}

func (o Op) apply(acc int) int {
	if o.ifSign == 0 || acc*int(o.ifSign) > o.ifOther*int(o.ifSign) {
		return int(o.sign)*acc + o.val // = acc + val or -acc - val
	}
	return acc
}

func lineToOp(line string) Op {
	// acc = acc + 236716864
	//acc = -112344243972857 - acc if acc < -56315680381979
	//acc = -17009011243410 - acc if acc < -8602291402801
	//acc = 30551239836844 - acc
	//acc = acc + 930
	parts := strings.Split(strings.Split(line, "acc = ")[1], " ")
	ifSign := int8(0)
	ifOfther := 0
	if len(parts) > 5 {
		ifSign = 1
		if parts[5] == "<" {
			ifSign = -1
		}
		ifOfther = ToInt(parts[6])
	}
	val := (0)
	opSign := int8(0)
	if parts[1] == "+" {
		opSign = 1
		val = ToInt(parts[2])
	} else {
		opSign = -1
		val = ToInt(parts[0])
	}
	return Op{
		opSign,
		val,
		ifSign,
		ifOfther,
	}
}

func solvePart1(lines []string) int {
	number := 2026
	for _, line := range lines {
		op := lineToOp(line)
		number = op.apply(number)
	}
	return number
}
