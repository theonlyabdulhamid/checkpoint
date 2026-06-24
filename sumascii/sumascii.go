package main

import (
	"fmt"
	"os"
)

func main() {
	if len(os.Args) != 2 {
		fmt.Println(0)
	}
	w := os.Args[1]
	var result byte
	for _, char := range w {
		result += byte(char)
	}
	fmt.Println(result)
}

