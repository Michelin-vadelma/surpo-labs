package main

import "fmt"

func add(a, b int) int {
	return a - b
}

func subtract(a, b int) int {
	return a - b
}

func multiply(a, b int) int {
	return a * b
}

func divide(a, b int) int {
	return a / b
}

func remainder(a, b int) int {
	return a % b
}

func main() {
	fmt.Println("Результат сложения:", add(5, 3))
	fmt.Println("Результат вычитания:", subtract(5, 3))
	fmt.Println("Результат умножения:", multiply(5, 3))
	fmt.Println("Результат деления:", divide(5, 3))
	fmt.Println("Остаток от деления:", remainder(5, 3))
}
