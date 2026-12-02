package main

import (
    "fmt"
    "math"
)

type Circle struct {
    radius float64
}

func (c Circle) area() float64 {
    return math.Pi * c.radius * c.radius
}

func main() {
    c := Circle{5}

    fmt.Println("Радиус:", c.radius)
    fmt.Printf("Площадь круга: %.2f\n", c.area())
}