package main

import "fmt"

func main() {
    var n int

    fmt.Print("Сколько чисел? ")
    fmt.Scan(&n)

    nums := make([]int, n)

    for i := 0; i < n; i++ {
        fmt.Printf("Число %d: ", i+1)
        fmt.Scan(&nums[i])
    }

    fmt.Println("\nОбычный порядок:", nums)

    fmt.Print("Обратный порядок: ")
    for i := n - 1; i >= 0; i-- {
        fmt.Print(nums[i], " ")
    }
    fmt.Println()
}