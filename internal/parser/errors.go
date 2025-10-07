package parser

import (
	"fmt"

	"github.com/OkaniYoshiii/go-interpreter/internal/lexer"
)

func ParseError(message string) error {
	return fmt.Errorf("parse error: %s", message)
}

func UnexpectedToken(expected lexer.Token, received lexer.Token, position int) error {
	message := fmt.Sprintf("unexepected token: expected: %q, received: %q (position: %d)", expected.Litteral, received.Litteral, position)
	return fmt.Errorf("%w", ParseError(message))
}

func UnexpectedTokenType(expected lexer.TokenType, received lexer.TokenType, position int) error {
	message := fmt.Sprintf("unexpected token type: expected type \"%d\", received: \"%d\" (position: %d)", expected, received, position)
	return fmt.Errorf("%w", ParseError(message))
}
