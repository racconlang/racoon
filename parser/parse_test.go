package parser

import (
	"kompyla/ast"
	"kompyla/lexer"
	"testing"
)

func TestParse_LetStatement(t *testing.T) {
	input := `
		let x  = 5;
		let y = 10;
		let foobar = 100;
	`

	lexer := lexer.New(input)
	parser := New(lexer)

	program := parser.ParseProgram()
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
