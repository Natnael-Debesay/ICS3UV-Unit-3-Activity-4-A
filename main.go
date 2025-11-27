// Author: Natnael Debesay
// Version: 1.0.0
// Date 2025-11-26
// Fileoverview This program practices with If Then Else statement.

package main

import "fmt"

func main() {
	// variable declaration 
	var age int = 12


	// start of if structure or block
	if age == 75 {
		// if person is exactly 75 years old.
		fmt.Println("Ok, Boomer!")
	} else if age >= 18 {
		// If age is 18 years or older.
		fmt.Println("You are an adult.")
	} else if age >= 13 {
		// If age is 13 years or older.
		fmt.Println("You are a teenager!")
	} else {
		fmt.Println("You are not an adult!")
	}

	fmt.Println("\nDone.")
}