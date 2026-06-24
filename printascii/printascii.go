package main

import (
	"fmt"
	"os"
)

func main() {
	if len(os.Args) != 2 {
		return
	}
	w := os.Args[1]

	if len(w) != 1 {
		return
	}
	for _, r := range w {
		if r >= 'a' && r <= 'z' || r >= 'A' && r <= 'Z' {

			fmt.Println(int(r))
		} else {
			return
		}
	}

}
