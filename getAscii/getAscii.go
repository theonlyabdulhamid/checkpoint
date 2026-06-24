package main

import (
	"fmt"
	"os"
	"strconv"
)

func SetAscii(w string) string {
	var result int
	if len(w) != 1 {
		return "\n"
	}
	for _, char := range w {
		if int(char) < 0 && int(char) > 127 {

			return "\n"
		}
		result = int(char)
	}
	return strconv.Itoa(result) + "\n"

}
func main() {
	if len(os.Args) != 2 {
		fmt.Println()
		return
	}
	w := (os.Args[1])

	fmt.Println(SetAscii(w))
}
