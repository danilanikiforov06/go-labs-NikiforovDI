package main

import "fmt"

func main() {
    // Создаём массив из 5 целых чисел
    var numbers [5]int

    // Заполняем массив значениями
    numbers[0] = 10
    numbers[1] = 20
    numbers[2] = 30
    numbers[3] = 40
    numbers[4] = 50

    // Выводим массив на экран
    fmt.Println("Массив чисел:", numbers)
}