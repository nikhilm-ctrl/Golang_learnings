package main

import "fmt"

type People struct {
	Id   int
	Name string
}

type Name struct {
	People People
}

func main() {

	s := People{Id: 234, Name: "erteg"}

	fmt.Println(s)

}
