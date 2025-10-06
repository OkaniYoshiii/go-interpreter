package main

import (
	"fmt"
	"log"
	"os"

	"github.com/OkaniYoshiii/go-interpreter/internal/lexer"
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

	lex := lexer.Lexer{Text: content}
	skip := 1
	for i := 0; i < len(content); i += skip {
		token, n := lex.TokenAt(i)
		skip = n

		fmt.Println(token)
	}
}
