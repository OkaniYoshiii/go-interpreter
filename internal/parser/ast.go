package parser

import "github.com/OkaniYoshiii/go-interpreter/internal/lexer"

type AST struct {
	Nodes []Node
}

type Node struct {
	Node *Node
}

type VarStatement struct {
	Name  Identifier
	Value Expression
}

type Identifier struct {
	lexer.Token
}

type Expression struct {
	Tokens []lexer.Token
}
