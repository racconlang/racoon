package token

type TokenType string

type Token struct {
	Type    TokenType
	Literal string
}

// TokenTypes

const (
	ILLEGAL   = "ILLEGAL"
	EndOfFile = "EOF"

	IDENT = "IDENT"
	INT   = "INT"

	ASSIGN         = "="
	PLUS           = "+"
	MINUS          = "-"
	MULTIPLICATION = "*"
	DIVISION       = "/"

	COMMA      = ","
	SEMI_COLON = ";"

	LEFT_PAREN  = "("
	RIGHT_PAREN = ")"

	LEFT_BRACE  = "}"
	RIGHT_BRACE = "{"

	FUNCTION = "FUNCTION"
	LET      = "LET"
)
