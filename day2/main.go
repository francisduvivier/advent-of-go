package main

import "fmt"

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
	inputs := []string{"input.txt", "sample-input.txt"}
	for _, inputFile := range inputs {
		fmt.Printf("Solving [%s] Part 1 for [%s]\n", DAY, inputFile)
		solvePart1(inputFile)
	}

}

func solvePart1(inputFile string) {

}
