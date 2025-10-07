package parser

import (
	"fmt"

	"github.com/OkaniYoshiii/go-interpreter/internal/lexer"
)

type Parser struct {
	Tokens []lexer.Token
}

func (parser *Parser) Parse() (AST, error) {
	token := parser.Tokens[0]

	switch token.Type {
	case lexer.Var:
		stmt, n, err := parser.ParseVarStatement(0)
		if err != nil {
			return AST{}, err
		}
		fmt.Println(stmt.Name, n)
	}

	return AST{}, nil
}

// Parses a "var" statement
// "position" is the index of the first token
// of the statement (which should have a "Var" type)
// Returns the statements and the
// number of tokens in the statement
func (parser *Parser) ParseVarStatement(position int) (VarStatement, int, error) {
	stmt := VarStatement{}
	cursor := position

	identifier := lexer.Token{
		Litteral: "var",
		Type:     lexer.Var,
	}

	if err := parser.ExpectTokenAt(identifier, cursor); err != nil {
		return VarStatement{}, 0, err
	}

	cursor++

	space := lexer.Token{
		Litteral: " ",
		Type:     lexer.Whitespace,
	}

	if err := parser.ExpectTokenAt(space, cursor); err != nil {
		return VarStatement{}, 0, nil
	}

	cursor++

	if parser.Tokens[cursor].Type != lexer.Identifier {
		return VarStatement{}, 0, UnexpectedTokenType(lexer.Identifier, parser.Tokens[cursor].Type, cursor)
	}

	stmt.Name = Identifier{Token: parser.Tokens[cursor]}

	cursor++

	i, err := parser.ExpectAssignmentAt(cursor)
	if err != nil {
		return VarStatement{}, 0, err
	}

	cursor += i

	for i := cursor; i < len(parser.Tokens); i++ {
		token := parser.Tokens[i]
		if token.Type == lexer.Whitespace && token.Litteral == "\n" {
			break
		}

		stmt.Value.Tokens = append(stmt.Value.Tokens, token)
		cursor++
	}

	return stmt, cursor - position, nil
}

func (parser *Parser) ExpectTokenAt(expected lexer.Token, position int) error {
	token := parser.Tokens[position]
	if token != expected {
		return UnexpectedToken(expected, token, position)
	}

	return nil
}

func (parser *Parser) ExpectAssignmentAt(position int) (int, error) {
	cursor := position
	expected := [3]lexer.Token{}

	space := lexer.Token{
		Litteral: " ",
		Type:     lexer.Whitespace,
	}

	equal := lexer.Token{
		Litteral: "=",
		Type:     lexer.EqualSign,
	}

	expected[0] = space
	expected[1] = equal
	expected[2] = space

	for i := range len(expected) {
		if err := parser.ExpectTokenAt(expected[i], cursor); err != nil {
			return 0, err
		}

		cursor++
	}

	return len(expected), nil
}
