package main

import "fmt"

func add(a int, b int) int {
	return a + b
}

func fullName(firstName string, lastName string) string {
	return firstName + " " + lastName
}

func arit() {
	result := add(5, 3)
	name := fullName("Adetayo", "Orimoloye")
	fmt.Println(name, "The result of adding 5 and 3 is:", result)
}