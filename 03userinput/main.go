package main

import (
	"bufio"
	"fmt"
	"os"
)

func main() {
	/* normal way:
	var name string
	fmt.Print("Enter your name: ")
	fmt.Scanln(&name)
	fmt.Printf("Hello, %s!", name) */

	//using buffered reader
	reader := bufio.NewReader(os.Stdin)
	fmt.Print("Enter your name: ")

	/*NOTE:
	input, err := reader.ReadString('\n') //to read the input from the user and store it in the variable input and to handle the error if any

	_ , err := reader.ReadString('\n') //to ignore the error

	input, _ := reader.ReadString('\n') //to ignore the error but it is not a good practice to ignore the error because it can cause problems in the future. */

	input, _ := reader.ReadString('\n')
	fmt.Println("Hello !!", input)
	fmt.Printf("Type of input is %T", input)  //input is of type string
	fmt.Println("Type of input is \n", input) //to show the new line character

}
