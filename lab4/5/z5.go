package main

import "fmt"

func main() {
    var n int
    fmt.Print("Сколько чисел сложить? ")
    fmt.Scan(&n)

    sum := 0

    for i := 1; i <= n; i++ {
        var num int
        fmt.Printf("Число %d: ", i)
        fmt.Scan(&num)
        sum += num
    }

    fmt.Println("Сумма:", sum)
}