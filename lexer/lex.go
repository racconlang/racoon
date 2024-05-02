package lexer

import (
	"kompyla/token"
)

type Lexer struct {
	input    string
	position int // points to the character just read
	cursor   int // points to the character to be read.
	ch       byte
}

func New(input string) *Lexer {
	l := &Lexer{input: input}
	l.readChar()
	return l
}

func (l *Lexer) NextToken() token.Token {
	var tok token.Token

	switch l.ch {
	case '=':
		tok = l.newToken(token.ASSIGN, l.ch)
	case '+':
		tok = l.newToken(token.PLUS, l.ch)
	case '*':
		tok = l.newToken(token.MULTIPLICATION, l.ch)
	case '/':
		tok = l.newToken(token.DIVISION, l.ch)
	case ',':
		tok = l.newToken(token.COMMA, l.ch)
	case ';':
		tok = l.newToken(token.SEMI_COLON, l.ch)
	case '(':
		tok = l.newToken(token.LEFT_PAREN, l.ch)
	case ')':
		tok = l.newToken(token.RIGHT_PAREN, l.ch)
	case '}':
		tok = l.newToken(token.LEFT_BRACE, l.ch)
	case '{':
		tok = l.newToken(token.RIGHT_BRACE, l.ch)
	case 0:
		tok.Literal = ""
		tok.Type = token.EndOfFile
	}

	l.readChar()
	return tok
}

func (l *Lexer) readChar() {
	if l.cursorIsAtEndOfLine() {
		l.ch = 0 // this indicates null or EOF
	} else {
		l.ch = l.input[l.cursor]
	}
	l.position = l.cursor
	l.cursor++
}

func (l *Lexer) cursorIsAtEndOfLine() bool {
	return l.cursor >= len(l.input)
}

func (l *Lexer) newToken(t token.TokenType, ch byte) token.Token {
	return token.Token{
		Type:    t,
		Literal: string(ch),
	}
}
