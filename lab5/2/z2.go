package main

import "fmt"

type Person struct {
    name string
    age  int
}

func (p *Person) birthday() {
    p.age++
}

func main() {
    p := Person{"Анна", 25}

    fmt.Println("До дня рождения:")
    fmt.Println("Имя:", p.name)
    fmt.Println("Возраст:", p.age)

    p.birthday()

    fmt.Println("\nПосле дня рождения:")
    fmt.Println("Имя:", p.name)
    fmt.Println("Возраст:", p.age)
}