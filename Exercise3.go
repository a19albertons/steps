package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
)

func main(){
	// Ask about the number of cases, declare a variable and storage the number of cases
	fmt.Println("The number of cases")
	var numCases int
	fmt.Scanln(&numCases)

	// Create a loop with the number of cases
	for i := 0; i < numCases ; i++ {
		// Ask about the number of steps and how many can you climb?
		fmt.Println("Total steps and the number of steps you can climb")
		reader := bufio.NewReader(os.Stdin)
		text, _ := reader.ReadString('\n')

		// This eliminate the end "\n"
		text = strings.TrimSpace(text)

		// This split the string to get both parts
		parts := strings.Split(text, " ")
		step, _:= strconv.Atoi(parts[0])
		jump, _ := strconv.Atoi(parts[1])

		// this section do the calculate which you get the number of times you have to climb steps
		stepCount := (step / jump)
		if step % jump != 0 {
			stepCount++
		}

		// Print the number of times
		fmt.Println(stepCount)
	}
}