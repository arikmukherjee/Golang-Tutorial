package main

import "fmt"

//jwtToken := 600000 // not recommended to use shorthand for global variables, but we can use it for local variables
const LoginToken string = "abc123" // constant variable, cannot be changed

func main() {
	var name string = "John"
	println("Hello, " + name + "!")
	fmt.Printf("Type of variable is %T \n", name)
	fmt.Println("Type of variable is :", fmt.Sprintf("%T", name))

	var isLoggedIn bool = true
	fmt.Printf("Type of variable is %T \n", isLoggedIn)
	fmt.Println("Type of variable is :", fmt.Sprintf("%T", isLoggedIn))

	var SmallVal uint8 = 255
	fmt.Println(SmallVal)
	fmt.Printf("Type of variable is %T \n", SmallVal)
	fmt.Println("Type of variable is :", fmt.Sprintf("%T", SmallVal))

	// var SmallFloat float32 = 255.4266212656516215
	// fmt.Println(SmallFloat)
	// fmt.Printf("Type of variable is %T \n", SmallFloat)
	// fmt.Println("Type of variable is :", fmt.Sprintf("%T", SmallFloat))

	var SmallFloat float64 = 255.4266212656516215
	fmt.Println(SmallFloat)
	fmt.Printf("Type of variable is %T \n", SmallFloat)
	fmt.Println("Type of variable is :", fmt.Sprintf("%T", SmallFloat))

	//default values
	var defaultInt int
	var defaultString string
	var defaultBool bool
	fmt.Printf("Default value of int is %d \n", defaultInt)         // default value of int is 0
	fmt.Printf("Default value of string is '%s' \n", defaultString) // default value of string is empty string ''
	fmt.Printf("Default value of bool is %t \n", defaultBool)       // default value of bool is false

	// implicit type inference
	var implicitName = "Alice"
	fmt.Println("Hello, " + implicitName + "!")
	fmt.Printf("Type of variable is %T \n", implicitName)
	fmt.Println("Type of variable is :", fmt.Sprintf("%T", implicitName))

	// short variable declaration
	shortName := "Bob"
	fmt.Println("Hello, " + shortName + "!")
	fmt.Printf("Type of variable is %T \n", shortName)
	fmt.Println("Type of variable is :", fmt.Sprintf("%T", shortName))

	//constants
	fmt.Println("Login token is: " + LoginToken)

	// multiple variable declaration
	var a, b, c int = 1, 2, 3
	fmt.Println("Values of a, b, c are:", a, b, c) // multiple variable declaration with same type
	var x, y, z = 1, "Hello", true
	fmt.Println("Values of x, y, z are:", x, y, z) // multiple variable declaration with different types
}
