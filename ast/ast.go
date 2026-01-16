package ast

import (
	"bytes"
	"kompyla/token"
)

type Node interface {
	TokenLiteral() string
	String() string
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

func (p *Program) String() string {
	var result bytes.Buffer

	for _, s := range p.Statements {
		result.WriteString(s.String())
	}

	return result.String()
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

func (ls *LetStatement) TokenLiteral() string { return ls.Token.Literal }
func (ls *LetStatement) statementNode()       {}
func (ls *LetStatement) String() string {
	var result bytes.Buffer

	// let lang = "come";
	result.WriteString(ls.TokenLiteral() + " ") // let
	result.WriteString(ls.Name.TokenLiteral())  // come
	result.WriteString(" = ")                   // =

	if ls.Value != nil {
		result.WriteString(ls.Value.String()) // "come"
	}
	result.WriteString(";") //;

	return result.String()
}

// Identifiers are expressions
type Identifier struct {
	Token token.Token // IDENT
	Value string
}

func (id *Identifier) TokenLiteral() string { return id.Token.Literal }
func (id *Identifier) expressionNode()      {}
func (id *Identifier) String() string       { return id.Value }

// Defines the structure of a return statement in come
// return <expression>
// example:
// return 5
// return add(10)
type ReturnStatement struct {
	Token       token.Token // return
	ReturnValue Expression
}

func (rs *ReturnStatement) TokenLiteral() string { return rs.Token.Literal }
func (rs *ReturnStatement) statementNode()       {}
func (rs *ReturnStatement) String() string {
	var result bytes.Buffer

	// return <expression>;
	result.WriteString(rs.TokenLiteral() + " ") // return

	if rs.ReturnValue != nil {
		result.WriteString(rs.ReturnValue.String() + "") // <expression>
	}

	result.WriteString(";") // ;

	return result.String()
}

// Defines the structure of an expression
//
// example:
// 5 + 40
// 4++
type ExpressionStatement struct {
	Token      token.Token
	Expression Expression
}

func (es *ExpressionStatement) statementNode()       {}
func (es *ExpressionStatement) TokenLiteral() string { return es.Token.Literal }
func (es *ExpressionStatement) String() (out string) {
	// 5+4
	if es.Expression != nil {
		out = es.Expression.String()
	}
	return out
}

type IntegerLiteral struct {
	Token token.Token // IDENT
	Value int64
}

func (id *IntegerLiteral) TokenLiteral() string { return id.Token.Literal }
func (id *IntegerLiteral) expressionNode()      {}
func (id *IntegerLiteral) String() string       { return id.Token.Literal }

type PrefixExpression struct {
	Token    token.Token //!,-,+,
	Operator string
	Right    Expression
}

func (id *PrefixExpression) TokenLiteral() string { return id.TokenLiteral() }
func (id *PrefixExpression) expressionNode()      {}
func (id *PrefixExpression) String() string {
	// -4 is transformed in (-4)
	var result bytes.Buffer

	result.WriteString("(")
	result.WriteString(id.Operator)
	result.WriteString(id.Right.String())
	result.WriteString(")")

	return result.String()
}

// Also consider it a BinaryExpression
type InfixExpression struct {
	Token    token.Token // +
	Right    Expression
	Left     Expression
	Operator string
}

func (id *InfixExpression) TokenLiteral() string { return id.TokenLiteral() }
func (id *InfixExpression) expressionNode()      {}
func (id *InfixExpression) String() string {
	// 4-4 is transformed in (4-4)
	var result bytes.Buffer

	result.WriteString("(")
	result.WriteString(id.Left.String())
	result.WriteString(" " + id.Operator + " ")
	result.WriteString(id.Right.String())
	result.WriteString(")")

	return result.String()
}

type Boolean struct {
	Token token.Token // True or False
	Value bool
}

func (b *Boolean) TokenLiteral() string { return b.Token.Literal }
func (b *Boolean) expressionNode()      {}
func (b *Boolean) String() string       { return b.Token.Literal }

type IfExpression struct {
	Token       token.Token
	Condition   Expression
	Consequence *BlockStatement
	Alternative *BlockStatement
}

func (ie *IfExpression) TokenLiteral() string { return ie.Token.Literal }
func (ie *IfExpression) expressionNode()      {}
func (ie *IfExpression) String() string {
	// if (condition) consequence else alternative
	var result bytes.Buffer

	result.WriteString("if")
	result.WriteString(ie.Condition.String())
	result.WriteString(" ")
	result.WriteString(ie.Consequence.String())

	// the else block is optional
	if ie.Alternative != nil {
		result.WriteString("else ")
		result.WriteString(ie.Alternative.String())
	}

	return result.String()
}

// BlockStatement is a statement that is enclosed between the {...}
type BlockStatement struct {
	Token      token.Token // {
	Statements []Statement
}

func (bs *BlockStatement) TokenLiteral() string { return bs.Token.Literal }
func (bs *BlockStatement) statementNode()       {}
func (bs *BlockStatement) String() string {
	var result bytes.Buffer

	for _, stmt := range bs.Statements {
		result.WriteString(stmt.String())
	}

	return result.String()
}

// fn <parameters> <block statement>
type FunctionExpression struct {
	Token      token.Token //fn
	Name       *Identifier
	Parameters []*Identifier
	Body       *BlockStatement
}

func (fl *FunctionExpression) expressionNode()      {}
func (fl *FunctionExpression) TokenLiteral() string { return fl.Token.Literal }
func (fl *FunctionExpression) String() string {
	var result bytes.Buffer

	//example: fun print () {}

	result.WriteString(fl.Token.Literal) // fun
	result.WriteString(fl.Name.String()) // print
	result.WriteString("(")              // (
	for i, param := range fl.Parameters {
		if i != 0 {
			result.WriteString(", ")
		}
		result.WriteString(param.String())
	}
	result.WriteString(") ")             // )
	result.WriteString(fl.Body.String()) // {}
	result.WriteString("")

	return result.String()
}
