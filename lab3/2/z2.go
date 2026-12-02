package main

import (
	"fmt"
	"go-labs-NikiforovDI/lab3/1/mathutils"
)

func main() {
	var number int

	fmt.Print("Введите число для вычисления факториала: ")
	fmt.Scan(&number)

	if number < 0 {
		fmt.Println("Ошибка: факториал отрицательного числа не определён!")
		return
	}

	result := mathutils.Factorial(number)
	fmt.Printf("Факториал числа %d = %d\n", number, result)
}
