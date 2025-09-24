package main

import (
	"fmt"
	"strconv"
	"strings"
)

func main(){
	fmt.Println("Number of cases")
	var numCases int
	fmt.Scanln(&numCases)

	for i := 0; i < numCases ; i++ {
		fmt.Println("Escalones totales y numero de escalones")
		var text string
		fmt.Scanln(&text)
		parts := strings.Split(text, " ")
		step, _:= strconv.Atoi(parts[0])
		jump, _ := strconv.Atoi(parts[1])
		stepCount := (step / jump)
		if step % jump != 0 {
			stepCount++
		}
		fmt.Println(stepCount)
	}
}