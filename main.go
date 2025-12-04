package main

import "fmt"

func main() {

	var name string
	var age int

	fmt.Print("Enter Your Name : ")
	fmt.Scanln(&name)

	fmt.Print("Enter Your Age : ")
	fmt.Scanln(&age)

	fmt.Println("Your name is ", name, "Your age is ", age)
}
 