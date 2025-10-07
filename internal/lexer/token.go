package lexer

type TokenType int

const (
	Unknown TokenType = iota

	Whitespace

	Const
	Var

	Integer

	EqualSign
	PlusSign
	MinusSign
	MultiplicationSign
	DivisionSign

	LeftParenthesis
	RightParenthesis

	LeftBrace
	RightBrace

	Function

	Identifier
)

type Token struct {
	Type     TokenType
	Litteral string
}
