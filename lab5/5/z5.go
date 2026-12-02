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

func (r Rectangle) Area() float64 {
	return r.width * r.height
}

// Структура Circle
type Circle struct {
	radius float64
}

func (c Circle) Area() float64 {
	return math.Pi * c.radius * c.radius
}

// Функция принимает срез фигур и выводит площади
func printAreas(shapes []Shape) {
	for i, s := range shapes {
		fmt.Printf("Фигура %d: площадь = %.2f\n", i+1, s.Area())
	}
}

func main() {
	// Создаём срез фигур
	shapes := []Shape{
		Rectangle{10, 5},
		Circle{7},
		Rectangle{3, 4},
		Circle{2},
	}

	printAreas(shapes)
}