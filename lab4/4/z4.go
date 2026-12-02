package main

import (
    "fmt"
    "strings"
)

func main() {
    var s string

    fmt.Print("Введите строку: ")
    fmt.Scan(&s)

    up := strings.ToUpper(s)

    fmt.Println("В верхнем регистре:", up)
}