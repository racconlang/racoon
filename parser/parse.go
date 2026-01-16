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

// Pratt Parsing Algorithm
// Reference: https://matklad.github.io/2020/04/13/simple-but-powerful-pratt-parsing.html

// Operator Precedence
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

// the precedence increases downwards. ie Division & Multiplication has more precedence than Equals
var precedences = map[token.TokenType]int{
	token.EQUALS:         EQUALS,
	token.NOT_EQUAL:      EQUALS,
	token.LESS_THAN:      LESS_GREATER,
	token.GREATER_THAN:   LESS_GREATER,
	token.PLUS:           SUM,
	token.MINUS:          SUM,
	token.DIVISION:       PRODUCT,
	token.MULTIPLICATION: PRODUCT,
}

// check the precedence of a next token
func (p *Parser) peekPrecedence() int {
	if p, ok := precedences[p.peekToken.Type]; ok {
		return p
	}

	return LOWEST
}

// check the current precedence of the current token
func (p *Parser) currPrecedence() int {
	if p, ok := precedences[p.curToken.Type]; ok {
		return p
	}

	return LOWEST
}

func New(l *lexer.Lexer) (p *Parser) {
	p = &Parser{l: l}

	p.prefixParseFns = make(map[token.TokenType]prefixParseFn)

	p.registerPrefix(token.IDENT, p.parseIdentifier)
	p.registerPrefix(token.INT, p.parseIntegerLiteral)
	p.registerPrefix(token.BANG, p.parsePrefixExpression)
	p.registerPrefix(token.MINUS, p.parsePrefixExpression)
	p.registerPrefix(token.TRUE, p.parseBoolean)
	p.registerPrefix(token.FALSE, p.parseBoolean)
	p.registerPrefix(token.IF, p.parseIfExpression)
	p.registerPrefix(token.LEFT_PAREN, p.parseGroupedExpression)
	p.registerPrefix(token.FUNCTION, p.parseFunctionExpression)

	p.infixParseFns = make(map[token.TokenType]infixParseFn)
	p.registerInfix(token.PLUS, p.parseInfixExpression)
	p.registerInfix(token.MINUS, p.parseInfixExpression)
	p.registerInfix(token.NOT_EQUAL, p.parseInfixExpression)
	p.registerInfix(token.EQUALS, p.parseInfixExpression)
	p.registerInfix(token.DIVISION, p.parseInfixExpression)
	p.registerInfix(token.MULTIPLICATION, p.parseInfixExpression)
	p.registerInfix(token.LESS_THAN, p.parseInfixExpression)
	p.registerInfix(token.GREATER_THAN, p.parseInfixExpression)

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

// ParseExpression follow Pratt Parsing Algorithm
//
// Explanation:
// Given
//
//  1. '*' has precedence of 2
//
//  2. '+' has precedence of 1
//
//     a + b * c * d + e
//     1   2   2   1
//
// When this wants to evaluated, it picks 'a' and sees the operator '+'
// where 'a' is the 'Left' and '+' is the operator. The Right is (b * c * d + e)
// which is an expression, parsing this expression we have to check the next operator
// after 'b' to know if a binds to b through + but no, that does not work because
// the precedence of '*' is greater than '+' meaning it has more binding power and binds
// b to c rather than a. It is very good to visualize the recursion
//
//	                      +
//						/   \
//					  +       e
//		            /    \
//	               a      *
//	                    /   \
//	                   *     d
//	                 /  \
//	                b    c
//	 ((a + ((b * c) * d)) + e)
//
// In-Order traversal starts from Left to Root to Right
func (p *Parser) parseExpression(precedence int) (leftExp ast.Expression) {
	prefixFn := p.prefixParseFns[p.curToken.Type]
	if prefixFn == nil {
		p.noPrefixParseFnError(p.curToken.Type)
		return leftExp
	}

	leftExp = prefixFn()

	// keep parsing until we meet a semi-colon or we encounter an operator with
	// precedence less than the current precedence then break the recursion
	//
	// in the example case of b * c * d it translate to (b * c) * d because
	// the precedence of the first '*' not less than the next operator's
	// precedence (in this case '*') it breaks the recursion and evaluates b * c.
	for !p.peekIs(token.SEMI_COLON) && precedence < p.peekPrecedence() {
		infixFn := p.infixParseFns[p.peekToken.Type]
		if infixFn == nil {
			return leftExp
		}

		p.nextToken()

		leftExp = infixFn(leftExp)
	}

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

// ()
func (p *Parser) parseGroupedExpression() (expr ast.Expression) {
	p.nextToken()

	expr = p.parseExpression(LOWEST)

	if !p.expectPeek(token.RIGHT_PAREN) {
		return expr
	}

	return expr
}

// fun <name> <parameters> <function body (block statement)>
func (p *Parser) parseFunctionExpression() ast.Expression {
	// fun
	expr := &ast.FunctionExpression{
		Token: p.curToken,
	}

	// parse function name function <name> `print`
	p.nextToken()
	expr.Name = &ast.Identifier{Token: p.curToken, Value: p.curToken.Literal}

	// if we don't have a '(' then it is malformed
	// fun print()
	//          ^
	if !p.expectPeek(token.LEFT_PAREN) {
		return nil
	}

	// <parameters> )
	expr.Parameters = p.parseFunctionParams()

	// expect to have a '{' signifying the start of the function body
	if !p.expectPeek(token.LEFT_BRACE) {
		return nil // malformed
	}

	// parse function body '{}'
	expr.Body = p.parseBlockStatement()

	return expr
}

// (), (param1), (param1, param2, param3)
func (p *Parser) parseFunctionParams() []*ast.Identifier {
	parameters := []*ast.Identifier{}

	// if this function has no parameter
	// fun print() {}
	// if        ^
	// then just return
	if p.peekIs(token.RIGHT_PAREN) {
		p.nextToken()
		return parameters
	}

	// if there are parameters pick the first parameter
	p.nextToken()

	// first parameter and add to the parameter list
	param := &ast.Identifier{Token: p.curToken, Value: p.curToken.Literal}
	parameters = append(parameters, param)

	// as long as there is a comma then there will be a parameter
	// fun print(name, age, height) {}
	for p.peekIs(token.COMMA) {
		p.nextToken() // move pass the comma
		p.nextToken() // move to the current parameter

		// add the parameter to the parameters lists
		param := &ast.Identifier{Token: p.curToken, Value: p.curToken.Literal}
		parameters = append(parameters, param)
	}

	// if we don't get a ')' closet parenthesis then it is malformed
	if !p.expectPeek(token.RIGHT_PAREN) {
		return nil
	}

	return parameters
}

// if condition { consequence } else { alternative }
func (p *Parser) parseIfExpression() ast.Expression {
	// if
	exp := &ast.IfExpression{
		Token: p.curToken,
	}
	p.nextToken()

	// condition
	exp.Condition = p.parseExpression(LOWEST)

	// {
	if !p.expectPeek(token.LEFT_BRACE) {
		return exp
	}

	// consequence }
	exp.Consequence = p.parseBlockStatement()

	// else
	if p.peekIs(token.ELSE) {
		p.nextToken()

		// {
		if !p.expectPeek(token.LEFT_BRACE) {
			return exp
		}

		// alternative }
		exp.Alternative = p.parseBlockStatement()
	}

	return exp
}

// parseBlockStatement calls the parseStatement till encounters a '}', the '}' marks
// then end of a block statement
//
// <[]statements> } else {<[]statements>}
func (p *Parser) parseBlockStatement() *ast.BlockStatement {
	blockStmt := &ast.BlockStatement{Token: p.curToken}
	blockStmt.Statements = []ast.Statement{}

	p.nextToken()

	// <[]statements> }
	for !p.curTokenIs(token.RIGHT_BRACE) && !p.curTokenIs(token.EndOfFile) {
		stmt := p.parseStatement()
		if stmt != nil {
			blockStmt.Statements = append(blockStmt.Statements, stmt)
		}
		p.nextToken()
	}

	return blockStmt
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

func (p *Parser) parseInfixExpression(left ast.Expression) ast.Expression {

	//left
	expression := &ast.InfixExpression{
		Token:    p.curToken,
		Operator: p.curToken.Literal,
		Left:     left,
	}

	precedence := p.currPrecedence()

	p.nextToken()

	// Root + Right
	expression.Right = p.parseExpression(precedence)

	return expression
}

func (p *Parser) parseBoolean() ast.Expression {
	return &ast.Boolean{Token: p.curToken, Value: p.curTokenIs(token.TRUE)}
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
		p.nextToken() // move cursor to expectation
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
	errMsg := fmt.Sprintf("expected next token to be %s, got %s instead", t, p.peekToken.Type)
	p.errors = append(p.errors, errMsg)
}

func (p *Parser) noPrefixParseFnError(t token.TokenType) {
	msg := fmt.Sprintf("no prefix parse function found for %s", t)
	p.errors = append(p.errors, msg)
}
