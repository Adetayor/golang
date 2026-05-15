package main

import "fmt"

func greet(name string) string {
   return "Hello, " + name + "!" 
}

func main() {
    message := greet("Adetee")
    name := "Adetee"
    age := 30
    tall := true

    fmt.Printf("%c %c %c %c %c\n", 'a', '1','b','f','z')
    fmt.Println(message,"SuperStar, Jays World! My name is", name, "and I am", age, "years old. Am I tall?", tall)

    arit()
}
