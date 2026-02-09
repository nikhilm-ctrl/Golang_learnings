package main

import (
	"fmt"
	"strings"
	"unicode"
)

func main() {

	str1 := "Golang"
	str2 := "level"
	str3 := "listen"
	str4 := "silent"

	fmt.Println("Original=====>>>>>>", str1)
	fmt.Println("Reverser=====>>>", reverseString(str1))
	fmt.Println("isPalindrome", isPalindrome(str2))
	fmt.Println("Count vowels ===>>>", VowelCount(str3))
	fmt.Println("is Anaragm====>>>", isAnagram(str3, str4))
	fmt.Println("Remove dupliocate3===>>>>", removeDuplicate("Niikkkhhhiill"))

}

func removeDuplicate(s string) string {
	seen := make(map[rune]bool)
	var result strings.Builder
	for _, ch := range s {
		if !seen[ch] {
			seen[ch] = true
			result.WriteRune(ch)
		}
	}
	return result.String()
}

func isAnagram(s1, s2 string) bool {
	if len(s1) != len(s2) {
		return false
	}
	count := make(map[rune]int)	
	for _, ch := range s1 {
		count[ch]++
	}
	for _, ch := range s2 {
		count[ch]--
		if count[ch] < 0 {
			return false
		}
	}
	return true
}

func VowelCount(s string) int32 {
	count := 0
	for _, ch := range s {
		switch unicode.ToLower(ch) {

		case 'a', 'i', 'e', 'o', 'u':
			count++
		}
	}
	return int32(count)
}

func isPalindrome(s string) bool {
	rev := strings.ToLower(s)
	return s == reverseString(rev)
}

func reverseString(s string) string {

	r := []rune(s)
	for i := 0; i < len(r)/2; i++ {
		j := len(r) - 1 - i
		r[i], r[j] = r[j], r[i]
	}
	return string(r)
}
