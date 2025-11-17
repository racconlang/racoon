package parser

import (
	"fmt"
	"kompyla/ast"
	"kompyla/lexer"
	"kompyla/token"
)

type Parser struct {
	l *lexer.Lexer

	errors []string

	// capture the token at cursor's position
	curToken token.Token

	// captures the next token
	peekToken token.Token
}

func New(l *lexer.Lexer) (p *Parser) {
	p = &Parser{l: l}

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
		return nil // statement is nil be default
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

func (p *Parser) peekError(t token.TokenType) {
	errMsg := fmt.Sprintf("expected next token to be %s, got %s insted", t, p.peekToken.Type)
	p.errors = append(p.errors, errMsg)
}
