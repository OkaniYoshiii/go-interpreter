package lexer

import (
	"strconv"
	"unicode"
)

type Lexer struct {
	Text string
}

// Read the token at the position "position"
// and return the Token and the numbers of characters
// of the token
func (lexer *Lexer) TokenAt(position int) (Token, int) {
	token := Token{}

	litteral, n := lexer.ReadLitteralAt(position)

	token.Litteral = litteral
	token.Type = lexer.LitteralType(litteral)

	return token, n
}

func (lexer *Lexer) ReadLitteralAt(position int) (string, int) {
	char := rune(lexer.Text[position])

	if unicode.IsLetter(char) {
		return lexer.ReadWordAt(position)
	}

	if unicode.IsNumber(char) {
		return lexer.ReadNumberAt(position)
	}

	return string(char), 1
}

func (lexer *Lexer) ReadWordAt(position int) (string, int) {
	word := ""
	i := position
	for {
		char := rune(lexer.Text[i])
		if !unicode.IsLetter(char) {
			break
		}

		word += string(char)
		i += 1
	}

	return word, i - position
}

func (lexer *Lexer) ReadNumberAt(position int) (string, int) {
	number := ""
	i := position
	for {
		char := rune(lexer.Text[i])

		if !unicode.IsNumber(char) {
			break
		}

		number += string(char)

		i++
	}

	return number, i - position
}

func (lexer *Lexer) LitteralType(litteral string) TokenType {
	if len(litteral) == 0 {
		return Unknown
	}

	if _, err := strconv.Atoi(litteral); err == nil {
		return Integer
	}

	if len(litteral) == 1 {
		char := rune(litteral[0])

		if unicode.IsSpace(char) {
			return Whitespace
		}
	}

	switch litteral {
	case "=":
		return EqualSign
	case "+":
		return PlusSign
	case "-":
		return MinusSign
	case "/":
		return DivisionSign
	case "*":
		return MultiplicationSign
	case "(":
		return LeftParenthesis
	case ")":
		return RightParenthesis
	case "{":
		return LeftBrace
	case "}":
		return RightBrace
	case "func":
		return Function
	case "const":
		return Const
	case "var":
		return Var
	}

	if len(litteral) > 1 {
		return Identifier
	}

	return Unknown
}
