package main

import (
	"fmt"
	"runtime"
)

func main() {
	defer func() {
		if r := recover(); r != nil {
			fmt.Println("Recovered:", r)
		}
	}()
	defer func() {
		panic("Panic B")
	}()
	defer func() {
		panic("boom")
	}()
	fmt.Println("main")


	runtime1:=runtime.NumCPU()
	fmt.Println("COress ==>>>",runtime1)
}
