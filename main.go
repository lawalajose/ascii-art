package main

import (
	"ascii-art/internal"
	"fmt"
	"os"
)

func main() {

	sentence := os.Args[1]
	result := internal.Ascii(sentence)
	fmt.Print(result)

}
