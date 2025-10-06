package main

import (
	"fmt"
	"log"
	"os"
)

func main() {
	args := os.Args

	if len(args) < 2 {
		log.Fatal("wrong number of arguments")
	}

	filename := args[1]

	bytes, err := os.ReadFile(filename)
	if err != nil {
		message := fmt.Errorf("error while reading file : %w", err)
		log.Fatal(message)
	}

	content := string(bytes)
	fmt.Println(content)
}
