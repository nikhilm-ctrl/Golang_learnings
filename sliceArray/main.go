package main

import "fmt"

func main() {
	name := make([]string, 10) //slice

	var slic []int//slice

	arr:=[3]int{1,2,3}
	fmt.Println("Array ===>>",arr)

	arr[0]=100
	fmt.Println("After massage ",arr)

	slic = append(slic, 3)

	slic = append(slic, 2)

	name = append(name, "Nikhil")

	fmt.Println("Slice value and length", slic, len(slic), cap(slic))
}
