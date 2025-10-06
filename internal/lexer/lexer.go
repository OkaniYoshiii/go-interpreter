package lexer

import (
	"strings"
)

type Lexer struct {
	Text string
}

// Read the token at the position "position"
// and return the Token and the numbers of characters
// of the token
func (lexer *Lexer) TokenAt(position int) (Token, int) {
	token := Token{}
	token.Litteral = string(lexer.Text[position])

	if str := strings.TrimSpace(token.Litteral); len(str) == 0 {
		token.Type = Whitespace
		return token, 1
	}

	read := 1
	switch token.Litteral {
	case "=":
		token.Type = EqualSign
	case "+":
		token.Type = PlusSign
	case "-":
		token.Type = MinusSign
	case "/":
		token.Type = DivisionSign
	case "*":
		token.Type = MultiplicationSign
	case "(":
		token.Type = LeftParenthesis
	case ")":
		token.Type = RightParenthesis
	case "{":
		token.Type = LeftBrace
	case "}":
		token.Type = RightBrace
	}

	return token, read
}
