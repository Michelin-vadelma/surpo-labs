package main

import "fmt"

func main() {
	name := "Михаил"
	fmt.Print("Здравствуйте, " + name + "! ")
	printWish()
}

func printWish() {
	fmt.Println("Хорошего дня!")
}
