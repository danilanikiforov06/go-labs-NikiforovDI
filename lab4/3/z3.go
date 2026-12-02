package main

import "fmt"

func main() {
    // Создаём карту с людьми
    people := map[string]int{
        "Анна":  25,
        "Иван":  30,
        "Мария": 28,
        "Петр":  35,
    }

    fmt.Println("Начальный список:")
    for name, age := range people {
        fmt.Printf("%s - %d лет\n", name, age)
    }

    // Имя для удаления
    nameToDelete := "Иван"

    // Удаляем запись
    delete(people, nameToDelete)

    fmt.Println("\nПосле удаления", nameToDelete+":")
    for name, age := range people {
        fmt.Printf("%s - %d лет\n", name, age)
    }
}