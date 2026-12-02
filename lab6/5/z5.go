package main

import "fmt"

type Request struct {
    a, b   float64
    op     string
    result chan float64
}

func calculator(requests chan Request) {
    for req := range requests {
        var res float64
        switch req.op {
        case "+":
            res = req.a + req.b
        case "-":
            res = req.a - req.b
        case "*":
            res = req.a * req.b
        case "/":
            if req.b != 0 {
                res = req.a / req.b
            } else {
                fmt.Println("Ошибка: деление на ноль!")
                res = 0
            }
        }
        req.result <- res
    }
}

func main() {
    requests := make(chan Request)
    go calculator(requests)

    for {
        var a, b float64
        var op string

        fmt.Print("Введите операцию (a op b): ")
        fmt.Scan(&a, &op, &b)

        result := make(chan float64)
        requests <- Request{a, b, op, result}

        res := <-result
        fmt.Printf("%.2f %s %.2f = %.2f\n\n", a, op, b, res)
    }
}