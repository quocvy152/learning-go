package main

import (
	"fmt"
)

type Animals interface {
	Speak() string
}

type Dog struct {
	Name string
}

func (d Dog) Speak() string {
	return "Gau gau gau"
}

type Cat struct {
	Type string
}

func (c Cat) Speak() string {
	return "Meow meow meow"
}

func AnimalsAction(a Animals) string {
	return a.Speak()
}

func main() {
	// Basic types
	var isBool bool = true 
	var numInt int = 98
	var numUInt uint = 198
	var numFloat float64 = 3.4
	var numComplex complex64 = 12

	fmt.Println(isBool, numInt, numUInt, numFloat, numComplex)

	// Aggregate types
	// Array
	var numbers [3]int = [3]int{10, 12, 13}
	fmt.Println(numbers)

	// Slice
	fruits := []string{"Orange", "Mango", "Durian"}
	fruits = append(fruits, "Kiwi")
	fmt.Println(fruits)

	// Reference Types
	// Map
	scores := map[string]int {
		"Math": 10,
		"History": 7,
		"Chemistry": 5,
	}
	fmt.Println(scores["Math"])

	// Pointer
	x := 10
	p := &x
	fmt.Println("Value: ", *p)

	// Struct types
	type FootballPlayer struct {
		Name string
		Number int
		Position string
	}
	playerOne := FootballPlayer { Name: "Kylian Mbapper",Number: 10,Position: "Striker" }
	fmt.Println("Player name: ", playerOne.Name)

	dogOne := Dog{Name: "Scoopi"}
	fmt.Println(dogOne.Name, dogOne.Speak())
	
	catOne := Cat{Type: "England Cat"}
	fmt.Println(catOne.Type, catOne.Speak())
	
	actionAnimalsOne := AnimalsAction(dogOne)
	fmt.Println("Animals Action: ", actionAnimalsOne)

	actionAnimalsTwo := AnimalsAction(catOne)
	fmt.Println("Animals Action: ", actionAnimalsTwo)
}