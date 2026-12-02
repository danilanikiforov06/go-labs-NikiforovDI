package main

import "fmt"

func main() {
    // Создаём срез строк
    words := []string{"кот", "собака", "слон", "жираф", "бегемот"}
    fmt.Println("Строки:", words)

    // Находим самую длинную строку
    longest := words[0] // берём первую строку за эталон

    for i := 1; i < len(words); i++ {
        if len(words[i]) > len(longest) {
            longest = words[i]
        }
    }

    fmt.Println("Самая длинная строка:", longest)
}