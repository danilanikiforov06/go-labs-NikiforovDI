package main

import "fmt"

type Rectangle struct {
	width  float64
	height float64
}

func (r Rectangle) area() float64 {
	return r.width * r.height
}

func main() {
	var w, h float64

	fmt.Print("Введите ширину: ")
	fmt.Scan(&w)

	fmt.Print("Введите высоту: ")
	fmt.Scan(&h)

	rect := Rectangle{width: w, height: h}

	fmt.Println("\nШирина:", rect.width)
	fmt.Println("Высота:", rect.height)
	fmt.Println("Площадь:", rect.area())
}
