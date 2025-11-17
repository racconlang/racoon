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

	l.eatWhiteSpace()

	switch l.ch {
	case '=':
		if l.Peek() == '=' {
			curreChar := l.ch
			l.readChar() // read next character
			finalChar := string(curreChar) + string(l.ch)
			tok = token.Token{Type: token.EQUALITY, Literal: finalChar}
		} else {
			tok = l.newToken(token.ASSIGN, l.ch)
		}
	case '+':
		// check the next character
		if l.Peek() == '+' {
			currentChar := string(l.ch)
			l.readChar()
			finalChar := currentChar + string(l.ch)
			tok = token.Token{Type: token.INCREMENT, Literal: finalChar}
		} else {
			tok = l.newToken(token.PLUS, l.ch)
		}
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
		tok = l.newToken(token.RIGHT_BRACE, l.ch)
	case '{':
		tok = l.newToken(token.LEFT_BRACE, l.ch)
	case '!':
		if l.Peek() == '=' {
			curChar := l.ch
			l.readChar() // read next character
			finalChar := string(curChar) + string(l.ch)
			tok = token.Token{Type: token.NOT_EQUAL, Literal: finalChar}
		} else {
			tok = l.newToken(token.BANG, l.ch)
		}
	case '<':
		tok = l.newToken(token.LESS_THAN, l.ch)
	case '>':
		tok = l.newToken(token.GREATER_THAN, l.ch)
	case '-':
		if l.Peek() == '-' {
			curChar := l.ch
			l.readChar() // read the next character
			finalchar := string(curChar) + string(l.ch)
			tok = token.Token{Type: token.DECREMENT, Literal: finalchar}
		} else {
			tok = l.newToken(token.MINUS, l.ch)
		}
	case 0:
		tok.Literal = ""
		tok.Type = token.EndOfFile
	default:
		if isLetter(l.ch) {
			tok.Literal = l.readIdentifier()
			tok.Type = token.LookUpIDENT(tok.Literal)
			return tok
		} else if isDigit(l.ch) {
			tok.Type = token.INT
			tok.Literal = l.readNumber()
			return tok
		} else {
			tok = l.newToken(token.ILLEGAL, l.ch)
		}
	}

	l.readChar()
	return tok
}

func (l *Lexer) readIdentifier() string {
	position := l.position
	for isLetter(l.ch) {
		l.readChar()
	}
	return l.input[position:l.position]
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

func (l *Lexer) readNumber() string {
	postion := l.position
	for isDigit(l.ch) {
		l.readChar()
	}
	return l.input[postion:l.position]
}

func isLetter(ch byte) bool {
	return 'a' <= ch && ch <= 'z' || 'A' <= ch && ch <= 'Z' || ch == '_'
}

func isDigit(ch byte) bool {
	return '0' <= ch && ch <= '9'
}

func (l *Lexer) cursorIsAtEndOfLine() bool {
	return l.cursor >= len(l.input)
}

func (l *Lexer) eatWhiteSpace() {
	// if the character is a whitespace or newline or tab or space or null or non-breaking space
	for l.ch == '\t' || l.ch == '\n' || l.ch == '\v' || l.ch == '\f' || l.ch == '\r' || l.ch == ' ' || l.ch == 0x85 || l.ch == 0xA0 {
		l.readChar()
	}
}

func (l *Lexer) newToken(t token.TokenType, ch byte) token.Token {
	return token.Token{
		Type:    t,
		Literal: string(ch),
	}
}

func (l *Lexer) Peek() byte {
	if l.cursor >= len(l.input) {
		return 0
	} else {
		return l.input[l.cursor]
	}
}
