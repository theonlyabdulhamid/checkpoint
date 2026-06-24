package main

import (
	"fmt"
)

func NotDecimal(s string) string {
	// Your code here\
	res := ""
	for _, c := range s {
		res += string(c)
		if c == '.' {
			continue
		}
	}
	return res
}

func main() {
	fmt.Println(NotDecimal("0.1"))
	fmt.Println(NotDecimal("174.2"))
	fmt.Println(NotDecimal("12.5a"))
}
