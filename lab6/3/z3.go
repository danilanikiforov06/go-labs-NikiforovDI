package main

import (
    "fmt"
    "math/rand"
    "time"
)

// Горутина 1: генерирует случайные числа
func genNumbers(ch chan int) {
    for i := 0; i < 10; i++ {
        ch <- rand.Intn(100)
        time.Sleep(100 * time.Millisecond)
    }
    close(ch)
}

// Горутина 2: отправляет сообщения о чётности
func checkEven(ch chan string) {
    for i := 0; i < 10; i++ {
        num := rand.Intn(100)
        if num%2 == 0 {
            ch <- fmt.Sprintf("%d - чётное", num)
        } else {
            ch <- fmt.Sprintf("%d - нечётное", num)
        }
        time.Sleep(150 * time.Millisecond)
    }
    close(ch)
}

func main() {
    // Создаём два канала
    numCh := make(chan int)
    msgCh := make(chan string)

    // Запускаем горутины
    go genNumbers(numCh)
    go checkEven(msgCh)

    // Принимаем данные из обоих каналов
    for i := 0; i < 20; i++ {
        select {
        case num := <-numCh:
            fmt.Println("Число:", num)
        case msg := <-msgCh:
            fmt.Println("Сообщение:", msg)
        }
    }
}