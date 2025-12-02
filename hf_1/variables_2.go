package main

import "fmt"

func main() {
	var quantity int = 4
	var length, width float64 = 3.0, 1.4
	var customerName string = "Demon Cole"

	fmt.Println(customerName)
	fmt.Println("has ordered", quantity, "sheets")
	fmt.Println("each with an area of")
	fmt.Println(length*width, "square meters")
}