package main

import "fmt"

func main() {
 fmt.Println("Hello, Pointers!")

	myNumber := 23
	var ptr = &myNumber
	fmt.Println("Value of actual pointer is ", ptr) // To get the value of the pointer, we need to dereference it using *
	fmt.Println("Value of actual pointer is ", *ptr)

	*ptr = *ptr + 2
	fmt.Println("New value is: ", myNumber)

	// Default value of a pointer is nil
	var p *int
	fmt.Printf("p = %v\n", p)

	var x int = 10
	var p *int = &x
	fmt.Printf("x = %d\n", x)
	fmt.Printf("p = %v\n", p)
	fmt.Printf("*p = %d\n", *p)
}