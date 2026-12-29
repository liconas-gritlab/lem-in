package main

import (
	"fmt"
	"log"
	"os"
)

func LoadFromFile(path string) Graph {
	assertOk := func(err error){
		if (err != nil) {
			log.Fatalf("ERROR: %v", err)
		}
	}
	
	data, err := os.ReadFile(path)
	assertOk(err)

	source := string(data)
	graph, err := GenerateValidGraph(source)
	assertOk(err)
	
	// Henceforth assuming to finish without error
	fmt.Println(source)

	return graph
}