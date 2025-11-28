package token

type TokenType string

func (t TokenType) String() string {
	return string(t)
}

type Token struct {
	Type    TokenType
	Literal string
}

// TokenTypes

const (
	ILLEGAL   TokenType = "ILLEGAL"
	EndOfFile TokenType = "EOF"

	IDENT TokenType = "IDENT"
	INT   TokenType = "INT"

	ASSIGN         TokenType = "="
	PLUS           TokenType = "+"
	MINUS          TokenType = "-"
	MULTIPLICATION TokenType = "*"
	DIVISION       TokenType = "/"
	DECREMENT      TokenType = "--"
	INCREMENT      TokenType = "++"
	RAISE_TO_POWER TokenType = "^"

	COMMA        TokenType = ","
	SEMI_COLON   TokenType = ";"
	BANG         TokenType = "!"
	LESS_THAN    TokenType = "<"
	GREATER_THAN TokenType = ">"

	LEFT_PAREN  TokenType = "("
	RIGHT_PAREN TokenType = ")"

	LEFT_BRACE  TokenType = "{"
	RIGHT_BRACE TokenType = "}"

	FUNCTION  TokenType = "FUNCTION"
	LET       TokenType = "LET"
	IF        TokenType = "IF"
	MATCH     TokenType = "MATCH"
	ELSE      TokenType = "ELSE"
	RETURN    TokenType = "RETURN"
	TRUE      TokenType = "TRUE"
	FALSE     TokenType = "FALSE"
	FIRE      TokenType = "FIRE"
	EQUALS    TokenType = "=="
	NOT_EQUAL TokenType = "!="
)

var KeyWords = map[string]TokenType{
	"fun":    FUNCTION,
	"let":    LET,
	"if":     IF,
	"else":   ELSE,
	"return": RETURN,
	"match":  MATCH,
	"true":   TRUE,
	"false":  FALSE,
	"fire":   FIRE,
	"==":     EQUALS,
	"!=":     NOT_EQUAL,
}

func LookUpIDENT(identifier string) TokenType {
	// if 'identifier' is a keyword, then return the type
	if token, ok := KeyWords[identifier]; ok {
		return token
	}

	return IDENT
}
