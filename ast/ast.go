package ast

import "kompyla/token"

type Node interface {
	TokenLiteral() string
}

type Statement interface {
	Node
	statementNode()
}

type Expression interface {
	Node
	expressionNode()
}

type Program struct {
	Statements []Statement
}

// Returns the literal of the current token
func (p *Program) TokenLiteral() (l string) {
	if len(p.Statements) > 0 {
		l = p.Statements[0].TokenLiteral()
	}
	return l
}

// Defines the structure of a let statement in come
// let <identifier> = <expression>
// example:
// let name = "come-lang"
type LetStatement struct {
	Token token.Token // LET
	Name  *Identifier
	Value Expression
}

func (ls LetStatement) TokenLiteral() string { return ls.Token.Literal }
func (ls LetStatement) statementNode()       {}

// Identifiers are expressions
type Identifier struct {
	Token token.Token // IDENT
	Value string
}

func (id Identifier) TokenLiteral() string { return id.Token.Literal }
func (id Identifier) expressionNode()      {}

// Defines the structure of a return statement in come
// return <expression>
// example:
// return 5
// return add(10)
type ReturnStatement struct {
	Token       token.Token // return
	ReturnValue Expression
}

func (rs ReturnStatement) TokenLiteral() string { return rs.Token.Literal }
func (rs ReturnStatement) statementNode()       {}
