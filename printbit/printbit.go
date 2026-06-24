package main

import (
	"fmt"
	"os"
	"strconv"
)

func main() {
	if len(os.Args) != 2 {
		return
	}
	w, err := strconv.Atoi(os.Args[1])
	if err != nil {
		fmt.Println(00000000)
	}
	fmt.Println(strconv.FormatInt(int64(w), 2))

}
