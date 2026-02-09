package main

import "fmt"

func main() {

	m := make(map[string]int)

	m["nikhikl"] = 23

	m1 := map[string]int{
		"a": 1,
		"n": 123,
	}
	fmt.Println(m1)
	for i, ch := range m1 {
		fmt.Printf("Key is %s value is %v \n", i, ch)
	}
	//map string interface

	data := map[string]interface{}{
		"id":     12,
		"name":   "golang",
		"active": true,
	}

	for k, v := range data {
		switch val := v.(type) {
		case string:
			fmt.Println(k, "is string", val)

		case int:
			fmt.Println(k,"is int",val)
		}
	}

}
