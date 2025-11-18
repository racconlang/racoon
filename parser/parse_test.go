package parser

import (
	"kompyla/ast"
	"kompyla/lexer"
	"testing"
)

func TestParse_LetStatement(t *testing.T) {
	input := `
		let x = 5;
		let y = 10;
		let foobar = 100;
	`

	lexer := lexer.New(input)
	parser := New(lexer)

	program := parser.ParseProgram()
	checkParserErrors(t, parser)

	if program == nil {
		t.Fatalf("ParseProgram returned nil")
	}

	if len(program.Statements) != 3 {
		t.Fatalf("program.Statements produced %d, expected 3 statments", len(program.Statements))
	}

	tests := []struct {
		expectedIdentifier string
	}{
		{"x"},
		{"y"},
		{"foobar"},
	}

	for i, tt := range tests {
		statement := program.Statements[i]
		if !testLetStatement(t, statement, tt.expectedIdentifier) {
			return
		}
	}
}

func TestParse_ReturnStatement(t *testing.T) {
	input := `
		return a;
		return a + b;
		return print(40);
	`

	l := lexer.New(input)
	parser := New(l)

	program := parser.ParseProgram()
	checkParserErrors(t, parser)

	if len(program.Statements) != 3 {
		t.Fatalf("program.Statements produced %d, expected 3 statments", len(program.Statements))
	}

	for _, stmt := range program.Statements {
		if !testReturnStatement(t, stmt) {
			return
		}
	}
}

func TestParse_Expression(t *testing.T) {
	input := "scores"

	l := lexer.New(input)
	parser := New(l)

	program := parser.ParseProgram()
	checkParserErrors(t, parser)

	// validate program statements
	if len(program.Statements) != 1 {
		t.Fatalf("program does not have enough statements, got=%d", len(program.Statements))
	}

	stmt, ok := program.Statements[0].(*ast.ExpressionStatement)
	if !ok {
		t.Errorf("program.Statements[0] statement is not ast.ExpressionStatement, got=%T", program.Statements[0])
	}

	// get the identifier
	ident, ok := stmt.Expression.(*ast.Identifier)
	if !ok {
		t.Fatalf("expression is not ast.Identifier, got=%T", stmt.Expression)
	}
	if ident.Value != "scores" {
		t.Errorf("ident.Value is not %s. got=%T", input, ident.Value)
	}

	if ident.TokenLiteral() != "scores" {
		t.Errorf("ident.TokenLiteral() is not %s. got=%T", input, ident.Value)
	}

}

func TestParse_IntegerLiteralExpression(t *testing.T) {
	input := "5;"

	l := lexer.New(input)
	parser := New(l)

	program := parser.ParseProgram()
	checkParserErrors(t, parser)

	if len(program.Statements) != 1 {
		t.Fatalf("program does not have enough statements, got=%d", len(program.Statements))
	}

	stmt, ok := program.Statements[0].(*ast.ExpressionStatement)
	if !ok {
		t.Errorf("program.Statements[0] statement is not ast.ExpressionStatement, got=%T", program.Statements[0])
	}

	intLiteral, ok := stmt.Expression.(*ast.IntegerLiteral)
	if !ok {
		t.Fatalf("expression is not ast.Identifier, got=%T", stmt.Expression)
	}

	if intLiteral.Value != 5 {
		t.Errorf("integer literal value not %d, got=%d", 5, intLiteral.Value)
	}

	if intLiteral.TokenLiteral() != "5" {
		t.Errorf("intLiteral.TokenLiteral() not %s. got=%s", "5", intLiteral.TokenLiteral())
	}
}

func testReturnStatement(t *testing.T, stmt ast.Statement) (passed bool) {
	returnStmt, ok := stmt.(*ast.ReturnStatement)
	if !ok {
		t.Errorf("statement is not a ReturnStatement go=%T", stmt)
		return passed
	}

	if returnStmt.TokenLiteral() != "return" {
		t.Errorf("returnStmt.TokenLiteral not 'return', got %q", returnStmt.TokenLiteral())
		return passed
	}

	return passed
}

func testLetStatement(t *testing.T, stmt ast.Statement, identifier string) (passed bool) {
	// confirm if statement is a LetStatement
	if stmt.TokenLiteral() != "let" {
		t.Errorf("s.TokenLiteral not 'let' got=%q", stmt.TokenLiteral())
		return passed
	}

	// confirm if statement is a LetStatement
	letStmt, ok := stmt.(*ast.LetStatement)
	if !ok {
		t.Errorf("statement is not a LetStatement go=%T", stmt)
		return passed
	}

	// confirm if variable name matches expected identifier
	if letStmt.Name.Value != identifier {
		t.Errorf("letStmt.Name.Value not '%s' go=%q", identifier, letStmt.Name.Value)
		return passed
	}

	if letStmt.Name.TokenLiteral() != identifier {
		t.Errorf("letStmt.Name.TokenLiteral() not '%s'. got=%s", identifier, letStmt.Name.TokenLiteral())
		return passed
	}

	passed = true
	return passed
}

func checkParserErrors(t *testing.T, p *Parser) {
	errors := p.Errors()
	if len(errors) == 0 {
		return
	}

	t.Errorf("parser had %d while parsing code", len(errors))
	for _, err := range errors {
		t.Errorf("parser error: %q", err)
	}
	t.FailNow()
}
