package main

import "fmt"

// Функция считает средний возраст
func averageAge(people map[string]int) float64 {
    sum := 0
    count := 0

    for _, age := range people {
        sum += age
        count++
    }

    return float64(sum) / float64(count)
}

func main() {
    // Создаём карту
    people := map[string]int{
        "Анна":  25,
        "Иван":  30,
        "Мария": 28,
        "Петр":  35,
    }

    // Выводим всех
    fmt.Println("Список людей:")
    for name, age := range people {
        fmt.Printf("%s - %d лет\n", name, age)
    }

    // Считаем и выводим средний возраст
    avg := averageAge(people)
    fmt.Printf("\nСредний возраст: %.1f лет\n", avg)
}