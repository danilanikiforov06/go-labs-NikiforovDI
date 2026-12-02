package main

import "fmt"

func main() {
    
    people := map[string]int{
        "Анна":  25,
        "Иван":  30,
        "Мария": 28,
    }
    fmt.Println("Начальный список:", people)

    
    people["Петр"] = 35
    fmt.Println("После добавления Петра:", people)

    
    fmt.Println("\nВсе записи:")
    for name, age := range people {
        fmt.Printf("%s - %d лет\n", name, age)
    }
}