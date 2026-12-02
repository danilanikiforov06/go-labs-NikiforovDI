package main

import "fmt"

// Структура Book
type Book struct {
    title  string
    author string
    year   int
}

// Реализация интерфейса Stringer для Book
func (b Book) String() string {
    return fmt.Sprintf("'%s' (%d) — %s", b.title, b.year, b.author)
}

func main() {
    b1 := Book{"Война и мир", "Лев Толстой", 1869}
    b2 := Book{"Преступление и наказание", "Фёдор Достоевский", 1866}

    fmt.Println(b1)
    fmt.Println(b2)
}