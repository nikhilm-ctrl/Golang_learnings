package main

import (
	"fmt"
	"strings"
)

func main() {
	str := "Hello world"
	fmt.Println(reverseWords(str))
}

func reverseWords(s string) string{
	words:=strings.Split(s, " ")

	for i :=0;i<len(words);i++{
		words[i]=reverseString(words[i])
	}
	return strings.Join(words, " ")
}


func reverseString(s string) string {
	r := []rune(s)

	for i:=0;i<len(r)/2;i++{
		j:=len(r)-1-i
		r[j],r[i]=r[i],r[j]
	}

	return string(r)

}

// func reverseWords(s string) string {
// 	words := strings.Split(s, " ")

// 	for i := 0; i < len(words); i++ {
// 		words[i] = reverseString(words[i])
// 	}

// 	return strings.Join(words, " ")
// }

// func reverseString(s string) string {
// 	r := []rune(s)

// 	for i := 0; i < len(r)/2; i++ {
// 		j := len(r) - 1 -i
// 		r[i], r[j] = r[j], r[i]
// 	}

// 	return string(r)
// }
