package main

import (
	"bufio"
	"fmt"
	"os"
)

func main() {
	fmt.Print("Enter a grade: ")
	reader := bufio.NewReader(os.Stdin)
	// using blank identifier for error value and essentially discarding it
	input, _ := reader.ReadString('\n')
	fmt.Println(input)
}
