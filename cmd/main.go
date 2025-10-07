package main

import (
	"fmt"
	"log"
	"os"

	"github.com/OkaniYoshiii/go-interpreter/internal/lexer"
	"github.com/OkaniYoshiii/go-interpreter/internal/parser"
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

	lex := lexer.Lexer{Text: content}
	tokens := []lexer.Token{}
	skip := 1
	for i := 0; i < len(content); i += skip {
		token, n := lex.TokenAt(i)
		skip = n
		tokens = append(tokens, token)
	}

	pars := parser.Parser{
		Tokens: tokens,
	}

	_, err = pars.Parse()
	if err != nil {
		log.Fatal(err)
	}
}
