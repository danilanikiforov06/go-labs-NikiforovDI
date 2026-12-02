package main

import (
    "fmt"
    "go-labs-NikiforovDI/lab3/3/stringutils"
)

func main() {
    var text string

    fmt.Print("Введите строку для переворота: ")
    fmt.Scan(&text)

    reversed := stringutils.Reverse(text)

    fmt.Println("Исходная строка:", text)
    fmt.Println("Перевёрнутая строка:", reversed)
}