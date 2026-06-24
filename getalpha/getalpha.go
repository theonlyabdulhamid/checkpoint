package main

import (
	"fmt"
	"os"
	"strconv"
)

func main() {
	if len(os.Args) != 2 {
		fmt.Println()
	}
	w, _ := strconv.Atoi(os.Args[1])
	if w < 0 && w > 128 {
		fmt.Println()
	} else if w < 0 && w > 9 {
		fmt.Println()
	}
	fmt.Println(string(w))
}
