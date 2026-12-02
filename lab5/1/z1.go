package main

import "fmt"

type Person struct {
    name string
    age  int
}

func (p Person) print() {
    fmt.Println("Имя:", p.name)
    fmt.Println("Возраст:", p.age)
}

func main() {
    p := Person{"Анна", 25}
    p.print()
}