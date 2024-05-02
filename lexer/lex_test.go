package lexer

import (
	"kompyla/token"
	"testing"
)

func TestNextToken(t *testing.T) {
	input := `=+(){},;`

	tests := []struct {
		expectedType    token.TokenType
		expectedLiteral string
	}{
		{token.ASSIGN, "="},
		{token.COMMA, ","},
		{token.EndOfFile, ""},
		{token.LEFT_BRACE, "{"},
		{token.RIGHT_BRACE, "}"},
		{token.LEFT_PAREN, "("},
		{token.RIGHT_PAREN, ")"},
		{token.MINUS, "-"},
		{token.MULTIPLICATION, "*"},
		{token.PLUS, "+"},
		{token.SEMI_COLON, ";"},
	}

	l := New(input)

	for i, tt := range tests {
		tok := l.NextToken()

		if tok.Type != tt.expectedType {
			t.Fatalf("test[%d] - tokenType wrong, expected=%q, got=%q", i, tt.expectedType, tok.Type)
		}

		if tok.Literal != tt.expectedLiteral {
			t.Fatalf("test[%d] - tokenLiteral wrong, expected=%q, got=%q", i, tt.expectedLiteral, tok.Literal)
		}
	}
}
