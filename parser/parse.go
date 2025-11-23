package parser

import (
	"fmt"
	"kompyla/ast"
	"kompyla/lexer"
	"kompyla/token"
	"strconv"
)

type Parser struct {
	l *lexer.Lexer

	errors []string

	// capture the token at cursor's position
	curToken token.Token

	// captures the next token
	peekToken token.Token

	prefixParseFns map[token.TokenType]prefixParseFn
	infixParseFns  map[token.TokenType]infixParseFn
}

type (
	prefixParseFn func() ast.Expression
	infixParseFn  func(ast.Expression) ast.Expression
)

const (
	_ int = iota
	LOWEST
	EQUALS
	LESS_GREATER
	SUM
	PRODUCT
	PREFIX
	CALL
)

func New(l *lexer.Lexer) (p *Parser) {
	p = &Parser{l: l}

	p.prefixParseFns = make(map[token.TokenType]prefixParseFn)
	p.registerPrefix(token.IDENT, p.parseIdentifier)
	p.registerPrefix(token.INT, p.parseIntegerLiteral)
	p.registerPrefix(token.BANG, p.parsePrefixExpression)
	p.registerPrefix(token.MINUS, p.parsePrefixExpression)

	// we are calling nextToken twice at the intialization of the parser
	// this is because we want to populate curToken and peekToken
	p.nextToken() // peekToken is populated
	p.nextToken() // curToken is populated

	return p
}

func (p *Parser) nextToken() {
	p.curToken = p.peekToken
	p.peekToken = p.l.NextToken()
}

func (p *Parser) ParseProgram() (progam *ast.Program) {
	progam = &ast.Program{}
	progam.Statements = []ast.Statement{}

	// keep iterating through token till we reach EOF token
	for p.curToken.Type != token.EndOfFile {
		stmt := p.parseStatement()
		if stmt != nil {
			progam.Statements = append(progam.Statements, stmt)
		}
		p.nextToken()
	}

	return progam
}

func (p *Parser) Errors() []string {
	return p.errors
}

func (p *Parser) parseStatement() (stmt ast.Statement) {
	switch p.curToken.Type {
	case token.LET:
		stmt = p.parseLetStatement()
	case token.RETURN:
		stmt = p.parseReturnStatement()
	default:
		return p.parseExpressionStatement()
	}
	return stmt
}

// The syntax for let statement
//
// let <IDENT> = <EXPRESSION>
func (p *Parser) parseLetStatement() (lstmt *ast.LetStatement) {
	// let
	lstmt = &ast.LetStatement{Token: p.curToken}

	// validate the next part of the statement is <IDENT>
	if !p.expectPeek(token.IDENT) {
		return nil
	}

	// <IDENT>
	lstmt.Name = &ast.Identifier{Token: p.curToken, Value: p.curToken.Literal}

	// validate that the next token is the "=" token
	if !p.expectPeek(token.ASSIGN) {
		return nil
	}

	for !p.curTokenIs(token.SEMI_COLON) {
		p.nextToken()
	}

	return lstmt
}

// The syntax for return statement
//
// return <Expression>
func (p *Parser) parseReturnStatement() (rstmt *ast.ReturnStatement) {

	// return
	rstmt = &ast.ReturnStatement{Token: p.curToken}

	//skip expression
	for !p.curTokenIs(token.SEMI_COLON) {
		p.nextToken()
	}

	return rstmt
}

// The syntax for expression statement
//
// Example:
// <expression> + <expression>;
// 5 + 5;
func (p *Parser) parseExpressionStatement() (estmt *ast.ExpressionStatement) {
	// 5
	estmt = &ast.ExpressionStatement{Token: p.curToken}

	// + 5
	estmt.Expression = p.parseExpression(LOWEST)

	// ;
	if p.peekIs(token.SEMI_COLON) {
		p.nextToken()
	}

	return estmt
}

func (p *Parser) parseIdentifier() (id ast.Expression) {
	id = &ast.Identifier{Token: p.curToken, Value: p.curToken.Literal}
	return id
}

func (p *Parser) parseExpression(precedence int) (leftExp ast.Expression) {
	prefixFn := p.prefixParseFns[p.curToken.Type]
	if prefixFn == nil {
		p.noPrefixParseFnError(p.curToken.Type)
		return leftExp
	}

	leftExp = prefixFn()

	return leftExp
}

func (p *Parser) parseIntegerLiteral() ast.Expression {
	literal := &ast.IntegerLiteral{Token: p.curToken}

	value, err := strconv.ParseInt(p.curToken.Literal, 0, 64)
	if err != nil {
		msg := fmt.Sprintf("could not parse integer %q as integer", p.curToken.Literal)
		p.errors = append(p.errors, msg)
		return literal
	}

	literal.Value = value

	return literal
}

// parse prefix expressions like !5, -20, !isTaken
func (p *Parser) parsePrefixExpression() ast.Expression {
	// construct the prefix token <!>
	expression := &ast.PrefixExpression{
		Token:    p.curToken,
		Operator: p.curToken.Literal,
	}

	// move to the next token
	p.nextToken()

	// construct the right side in the prefix expression eg ! <5>
	expression.Right = p.parseExpression(PREFIX)

	return expression
}

func (p *Parser) curTokenIs(ttype token.TokenType) bool {
	return p.curToken.Type == ttype
}

func (p *Parser) peekIs(tType token.TokenType) bool {
	return p.peekToken.Type == tType
}

func (p *Parser) expectPeek(expectation token.TokenType) bool {
	// compare the current token and the expected type of token
	if p.peekIs(expectation) {
		p.nextToken() // move cursor forward
		return true
	}
	p.peekError(expectation) // track error, wrong expectation
	return false
}

func (p *Parser) registerPrefix(tType token.TokenType, fn prefixParseFn) {
	p.prefixParseFns[tType] = fn
}

func (p *Parser) registerInfix(tType token.TokenType, fn infixParseFn) {
	p.infixParseFns[tType] = fn
}

func (p *Parser) peekError(t token.TokenType) {
	errMsg := fmt.Sprintf("expected next token to be %s, got %s insted", t, p.peekToken.Type)
	p.errors = append(p.errors, errMsg)
}

func (p *Parser) noPrefixParseFnError(t token.TokenType) {
	msg := fmt.Sprintf("no prefix parse function found for %s", t)
	p.errors = append(p.errors, msg)
}
