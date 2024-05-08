package token

type TokenType string

type Token struct {
	Type    TokenType
	Literal string
}

// TokenTypes

const (
	ILLEGAL   TokenType = "ILLEGAL"
	EndOfFile TokenType = "EOF"

	IDENT = "IDENT"
	INT   = "INT"

	ASSIGN         = "="
	PLUS           = "+"
	MINUS          = "-"
	MULTIPLICATION = "*"
	DIVISION       = "/"

	COMMA        = ","
	SEMI_COLON   = ";"
	BANG         = "!"
	LESS_THAN    = "<"
	GREATER_THAN = ">"

	LEFT_PAREN  = "("
	RIGHT_PAREN = ")"

	LEFT_BRACE  = "{"
	RIGHT_BRACE = "}"

	FUNCTION  = "FUNCTION"
	LET       = "LET"
	IF        = "if"
	ELSE      = "else"
	RETURN    = "return"
	TRUE      = "true"
	FALSE     = "false"
	EQUALITY  = "=="
	NOT_EQUAL = "!="
)

var KeyWords = map[string]TokenType{
	"fun":    FUNCTION,
	"let":    LET,
	"if":     IF,
	"else":   ELSE,
	"return": RETURN,
	"true":   TRUE,
	"false":  FALSE,
	"==":     EQUALITY,
	"!=":     NOT_EQUAL,
}

func LookUpIDENT(identifier string) TokenType {
	// if 'identifier' is a keyword, then return the type
	if token, ok := KeyWords[identifier]; ok {
		return token
	}

	return IDENT
}
