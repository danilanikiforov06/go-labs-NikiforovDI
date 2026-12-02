package main

import (
    "fmt"
    "math"
)

// Интерфейс Shape
type Shape interface {
    Area() float64
}

// Структура Rectangle
type Rectangle struct {
    width  float64
    height float64
}

// Метод Area для Rectangle
func (r Rectangle) Area() float64 {
    return r.width * r.height
}

// Структура Circle
type Circle struct {
    radius float64
}

// Метод Area для Circle
func (c Circle) Area() float64 {
    return math.Pi * c.radius * c.radius
}

// Функция выводит площадь любой фигуры
func printArea(s Shape) {
    fmt.Printf("Площадь: %.2f\n", s.Area())
}

func main() {
    r := Rectangle{10, 5}
    c := Circle{7}

    fmt.Println("Прямоугольник:")
    printArea(r)

    fmt.Println("Круг:")
    printArea(c)
}