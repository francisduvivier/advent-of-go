package main

import (
	. "advent-of-go"
	"fmt"
	"strings"
)

func main() {
	var lines = ReadLines("day11", "input.txt")
	testSamplesPart1()
	printSolution(solvePart1(lines))
	testPart2(ReadLines("day11", "sample.txt"), 40)
	println("testSamplesPart2 ok!")
	printSolution(solvePart2(lines))
}

func solvePart2(lines []string) int {
	ops := make([]Op, len(lines))
	for i, line := range lines {
		ops[i] = lineToOp(line)
	}
	validOptsMap := make(map[int]map[int]bool)
	for i := -1; i < len(lines); i++ {
		validOptsMap[i] = make(map[int]bool)
	}
	getOptionsRec(2026, ops, len(ops)-1, validOptsMap)
	return len(validOptsMap[-1])
}

func getOptionsRec(currAcc int, ops []Op, opIndex int, foundOptions map[int]map[int]bool) {
	if foundOptions[opIndex][currAcc] {
		println("Duplicate found! at index ", ToStr(opIndex), ToStr(currAcc))
		return
	}
	foundOptions[opIndex][currAcc] = true

	if opIndex == -1 {
		if len(foundOptions[-1])%1000000 == 0 {
			println("Solution Found! total", ToStr(len(foundOptions[-1])))
		}
		return
	}
	op := ops[opIndex]
	prevAcc := op.applyReverse(currAcc)
	if op.ifOther == 0 {
		getOptionsRec(prevAcc, ops, opIndex-1, foundOptions)
	} else {
		if op.checkIf(prevAcc) {
			getOptionsRec(prevAcc, ops, opIndex-1, foundOptions)
		}
		if !op.checkIf(currAcc) {
			getOptionsRec(currAcc, ops, opIndex-1, foundOptions)
		}
	}
}

func testPart2(lines []string, expected int) {
	solution := solvePart2(lines)
	if solution != expected {
		panic(fmt.Sprintf("expected %d but got %d", expected, solution))
	}
}

func testSamplesPart1() {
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
	testPart1(ReadLines("day11", "sample.txt"), 3545)
	println("testSamplesPart1 ok!")
}

func testPart1(sampleLines []string, expected int) {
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
	if o.ifSign == 0 || o.checkIf(acc) {
		return int(o.sign)*acc + o.val // = acc + val or -acc - val
	}
	return acc
}

func (op Op) applyReverse(number int) int {
	updatedVal := -1 * int(op.sign) * op.val
	return (Op{op.sign, updatedVal, 0, 0}).apply(number)
}

func (o Op) checkIf(acc int) bool {
	return acc*int(o.ifSign) > o.ifOther*int(o.ifSign)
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
