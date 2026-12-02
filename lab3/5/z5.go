package main

import "fmt"

func main() {
    // Создаём срез
    slice := []int{10, 20, 30, 40, 50}
    fmt.Println("Начальный срез:", slice)

    // ДОБАВЛЯЕМ элемент в конец
    slice = append(slice, 60)
    fmt.Println("Добавили 60:", slice)

    // ДОБАВЛЯЕМ несколько элементов
    slice = append(slice, 70, 80)
    fmt.Println("Добавили 70, 80:", slice)

    // УДАЛЯЕМ элемент с индексом 2 (третий элемент, значение 30)
    index := 2
    slice = append(slice[:index], slice[index+1:]...)
    fmt.Println("Удалили элемент с индексом 2:", slice)

    // УДАЛЯЕМ первый элемент (индекс 0)
    slice = slice[1:]
    fmt.Println("Удалили первый элемент:", slice)
}