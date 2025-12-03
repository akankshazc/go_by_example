package main

import (
	"bufio"
	"fmt"
	"math/rand"
	"os"
)

func main() {
	target := rand.Intn(100) + 1 // rand.seed has been deprecated
	fmt.Println("I've chosen a random number between 1 and 100. Can you guess it?")
	fmt.Println(target)

	reader := bufio.NewReader(os.Stdin)

}
