package main

import (
	"fmt"
	"strings"
)

func main()  {
	fmt.Println("Its day 2")

	name := "Shubham Raj"

	var fname = strings.Split(name, " ")

	fmt.Println("The first name is :", fname[0])
	fmt.Printf("The last name is : %v", fname[len(fname)-1])
}