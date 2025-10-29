package main

import "fmt"

type Animal interface {
	Hablar() string
}

type Perro struct{}
type Gato struct{}
type Niño struct{}

func (p Perro) Hablar() string {
	return "Guau!"
}
func (g Gato) Hablar() string {
	return "Miau!"
}
func (n Niño) Hablar() string {
	return "Hola!"
}

func main() {

	niño := Animal(Niño{})
	fmt.Println("El niño dice:", niño.Hablar())

}
