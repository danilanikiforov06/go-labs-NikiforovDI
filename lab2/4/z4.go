package main

import (
	"fmt"
	"unicode/utf8"
)

// Функция возвращает количество символов
func Length(str string) int {
	return utf8.RuneCountInString(str)
}

func main() {
	var text string

	fmt.Print("Введите строку: ")
	fmt.Scan(&text)

	fmt.Println("Длина строки :", Length(text))
}
