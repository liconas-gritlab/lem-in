package main

import (
	"fmt"
)

func main() {
	graph := LoadFromFile("test.txt")

	fmt.Println(graph)
}
