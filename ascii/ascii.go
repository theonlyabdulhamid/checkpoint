package main

import (
	"fmt"
)

func main() {
	l := Ascii("Hello")
	p:= Ascii("")
	fmt.Println(l)
	fmt.Println(p)
}
func Ascii(str string) []byte {
	var result []byte
	if len(str)==0{
		return result
	}
	return []byte(str)
}
