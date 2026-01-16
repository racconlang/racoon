package parser

import (
	"fmt"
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

func TestFunctionExpressionParsing(t *testing.T) {
	input := `
		fun add(x,y) { x + y }
	`

	l := lexer.New(input)
	parser := New(l)
	program := parser.ParseProgram()

	checkParserErrors(t, parser)

	if len(program.Statements) != 1 {
		t.Fatalf("program.Statements does not contain %d statements. got=%d\n", 1, len(program.Statements))
	}

	stmt, ok := program.Statements[0].(*ast.ExpressionStatement)
	if !ok {
		t.Fatalf("program.Statements[0] is not ast.ExpressionStatement. got=%T", program.Statements[0])
	}

	function, ok := stmt.Expression.(*ast.FunctionExpression)
	if !ok {
		t.Fatalf("stmt.Expression is not ast.FunctionLiteral. got=%T", stmt.Expression)
	}

	if function.Name.String() != "add" {
		t.Fatalf("expected function expression name=add, got=%s", function.Name.String())
	}

	if len(function.Parameters) != 2 {
		t.Fatalf("function expression parameters wrong. want 2, got=%d\n", len(function.Parameters))
	}

	testLiteralExpression(t, function.Parameters[0], "x")
	testLiteralExpression(t, function.Parameters[1], "y")

	if len(function.Body.Statements) != 1 {
		t.Fatalf("function.Body.Statements does not contain %d statements. got=%d\n", 1, len(function.Body.Statements))
	}

	bodyStmt, ok := function.Body.Statements[0].(*ast.ExpressionStatement)
	if !ok {
		t.Fatalf("function.Body.Statements[0] is not ast.ExpressionStatement. got=%T", function.Body.Statements[0])
	}

	testInfixExpression(t, bodyStmt.Expression, "x", "+", "y")
}

func TestFunctionParametersParsing(t *testing.T) {
	tests := map[string]struct {
		input      string
		fnName     string
		paremeters []string
		body       []string
	}{
		"no parameter": {
			input:      `fun print(){}`,
			fnName:     "print",
			paremeters: []string{},
			body:       []string{},
		},
		"one parameter": {
			input: `fun toLower(name){
			 	name
			}`,
			fnName:     "toLower",
			paremeters: []string{"name"},
			body:       []string{"name"},
		},
		"multiple parameters": {
			input:      `fun concatenate(name, age){ name + age }`,
			fnName:     "concatenate",
			paremeters: []string{"name", "age"},
			body:       []string{"name + age"},
		},
	}

	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			l := lexer.New(test.input)
			p := New(l)
			program := p.ParseProgram()

			checkParserErrors(t, p)

			if len(program.Statements) != 1 {
				t.Fatalf("program.Statements does not contain %d statements. got=%d\n", 1, len(program.Statements))
			}

			stmt, ok := program.Statements[0].(*ast.ExpressionStatement)
			if !ok {
				t.Fatalf("program.Statements[0] is not ast.ExpressionStatement. got=%T", program.Statements[0])
			}

			function, ok := stmt.Expression.(*ast.FunctionExpression)
			if !ok {
				t.Fatalf("stmt.Expression is not ast.FunctionLiteral. got=%T", stmt.Expression)
			}

			if function.Name.String() != test.fnName {
				t.Fatalf("expected function expression name=%s, got=%s", test.fnName, function.Name.String())
			}

			if len(function.Parameters) != len(test.paremeters) {
				t.Fatalf("expected function parameter length to %d, got %d", len(function.Parameters), len(test.paremeters))
			}

			for idx, value := range test.paremeters {
				testLiteralExpression(t, function.Parameters[idx], value)
			}

			if len(function.Body.Statements) != len(test.body) {
				t.Fatalf("expected function.Body.Statements to %d statements. got=%d\n", len(test.body), len(function.Body.Statements))
			}
		})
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

func TestParse_IdentifierExpression(t *testing.T) {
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

	if !testIdentifier(t, stmt.Expression, input) {
		return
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

	if !testIntegerLiteral(t, stmt.Expression, 5) {
		return
	}
}

func TestParse_PrefixExpression(t *testing.T) {
	tests := []struct {
		input    string
		operator string
		val      interface{}
	}{
		{
			input:    "!5",
			operator: "!",
			val:      5,
		},
		{
			input:    "-5",
			operator: "-",
			val:      5,
		},
		{
			input:    "!true",
			operator: "!",
			val:      true,
		},
		{
			input:    "!false",
			operator: "!",
			val:      false,
		},
	}

	for _, tt := range tests {
		lexer := lexer.New(tt.input)
		parser := New(lexer)

		program := parser.ParseProgram()
		checkParserErrors(t, parser)

		if len(program.Statements) != 1 {
			t.Fatalf("program.Statements does not contain %d statement, got=%d\n %v", 1, len(program.Statements), program.Statements)
		}

		stmt, ok := program.Statements[0].(*ast.ExpressionStatement)
		if !ok {
			t.Fatalf("program.Statements[0] is not an expression statement, got=%T", program.Statements[0])
		}

		prefixExp, ok := stmt.Expression.(*ast.PrefixExpression)
		if !ok {
			t.Fatalf("statement expression is not a prefix expression got=%T", stmt.Expression)
		}

		if prefixExp.Operator != tt.operator {
			t.Fatalf("prefix.Operator is not %s. got=%s", tt.operator, prefixExp.Operator)
		}

		// Left
		//
		// NOTE: when testing prefix expressions the integer/boolean is always stored in the Right property of
		// then PrefixExpression meaning that is what should be tested not the whole prefix expression
		switch value := tt.val.(type) {
		case bool:
			testBooleanLiteral(t, prefixExp.Right, value)
		case int64:
			testIntegerLiteral(t, prefixExp.Right, value)
		}
	}
}

func TestParse_InfixExpression(t *testing.T) {
	// just for information purposes when studying trees data structure
	// the in-order traversal mechanism follows this left-Root(operator)-Right pattern
	// infixExpression is handled using in-order traversal where the root node is determined
	// by precendence
	//
	// 5 + 5 becomes
	//    (root -  operator)
	// 	    +
	// 	   / \
	// 	  5	  5
	// (left) (right)
	infixtests := []struct {
		input    string
		left     interface{}
		operator string
		right    interface{}
	}{
		{"5+5", 5, "+", 5},
		{"5-5", 5, "-", 5},
		{"5 == 5", 5, "==", 5},
		{"5*5", 5, "*", 5},
		{"5<5", 5, "<", 5},
		{"5>5", 5, ">", 5},
		{"5/5", 5, "/", 5},
		{"true==true", true, "==", true},
		{"true != false", true, "!=", false},
		{"false==false", false, "==", false},
	}

	for _, tt := range infixtests {
		lexer := lexer.New(tt.input)
		parser := New(lexer)

		program := parser.ParseProgram()
		checkParserErrors(t, parser)

		if len(program.Statements) != 1 {
			t.Fatalf("program.Statements does not contain %d statement, got=%d\n %v", 1, len(program.Statements), program.Statements)
		}

		stmt, ok := program.Statements[0].(*ast.ExpressionStatement)
		if !ok {
			t.Fatalf("program.Statements[0] is not ast.ExpressionStatement. got=%T", program.Statements[0])
		}

		expression, ok := stmt.Expression.(*ast.InfixExpression)
		if !ok {
			t.Fatalf("expression is not ast.InfixExpression. got=%T", stmt.Expression)
		}

		if !testInfixExpression(t, expression, tt.left, tt.operator, tt.right) {
			return
		}
	}
}

func TestParse_OperatorPrecedenceParsing(t *testing.T) {
	tests := []struct {
		input    string
		expected string
	}{
		{
			input:    "true",
			expected: "true",
		},
		{
			input:    "false",
			expected: "false",
		},
		{
			input:    "1 + (2+3) + 4",
			expected: "((1 + (2 + 3)) + 4)",
		},
		{
			input:    "(5 + 5) * 2",
			expected: "((5 + 5) * 2)",
		},
		{
			input:    "-(5 + 5)",
			expected: "(-(5 + 5))",
		},
		{
			input:    "!(true == true)",
			expected: "(!(true == true))",
		},
		{
			input:    "3 > 5 == false",
			expected: "((3 > 5) == false)",
		},
		{
			input:    "3 > 5 == true",
			expected: "((3 > 5) == true)",
		},
		{
			input:    "-a * b",
			expected: "((-a) * b)",
		},
		{
			input:    "a + b * c * d + e",
			expected: "((a + ((b * c) * d)) + e)",
		},
		{
			input:    "!-a",
			expected: "(!(-a))",
		},
		{
			input:    "a + b + c",
			expected: "((a + b) + c)",
		},
		{
			input:    "a + b * c + d / e -f",
			expected: "(((a + (b * c)) + (d / e)) - f)",
		},
		{
			input:    "3 + 4 * 5 == 3 * 1 + 4 * 5",
			expected: "((3 + (4 * 5)) == ((3 * 1) + (4 * 5)))",
		},
	}

	for _, tt := range tests {
		lexer := lexer.New(tt.input)
		parser := New(lexer)

		program := parser.ParseProgram()
		checkParserErrors(t, parser)

		actual := program.String()
		if actual != tt.expected {
			t.Errorf("expected=%q, got=%q", tt.expected, actual)
		}
	}
}

func TestParse_BooleanExpression(t *testing.T) {
	tests := []struct {
		input string
		val   bool
	}{
		{input: "true", val: true},
		{input: "false", val: false},
	}

	for _, tt := range tests {
		lexer := lexer.New(tt.input)
		parser := New(lexer)

		program := parser.ParseProgram()
		checkParserErrors(t, parser)

		if len(program.Statements) != 1 {
			t.Fatalf("program.Statements does not contain %d statement, got=%d\n", 1, len(program.Statements))
		}

		stmt, ok := program.Statements[0].(*ast.ExpressionStatement)
		if !ok {
			t.Fatalf("program.Statements[0] is not ast.ExpressionStatement. got=%T", program.Statements[0])
		}

		if !testBooleanLiteral(t, stmt.Expression, tt.val) {
			return
		}

	}
}

func TestParse_IfExpression(t *testing.T) {
	input := `if a < b { a }`

	lexer := lexer.New(input)
	parser := New(lexer)

	program := parser.ParseProgram()
	checkParserErrors(t, parser)

	if len(program.Statements) != 1 {
		t.Fatalf("program.Statements does not contain %d statement, got=%d\n", 1, len(program.Statements))
	}

	stmt, ok := program.Statements[0].(*ast.ExpressionStatement)
	if !ok {
		t.Fatalf("program.Statements[0] is not ast.ExpressionStatement. got=%T", program.Statements[0])
	}

	// if
	ifStmt, ok := stmt.Expression.(*ast.IfExpression)
	if !ok {
		t.Errorf("expression is not ast.IfExpression. got=%T", ifStmt)
	}

	// condition (a < b)
	condition, ok := ifStmt.Condition.(*ast.InfixExpression)
	if !ok {
		t.Fatalf("condition expression is not ast.InfixExpression, got=%T", condition)
	}

	if !testInfixExpression(t, condition, "a", "<", "b") {
		return
	}

	// consequence { x }
	if len(ifStmt.Consequence.Statements) != 1 {
		t.Fatalf("Consequence.Statements does not contain %d statement, got=%d\n", 1, len(ifStmt.Consequence.Statements))
	}

	consequence, ok := ifStmt.Consequence.Statements[0].(*ast.ExpressionStatement)
	if !ok {
		t.Fatalf("Statements[0] is not ast.ExpressionStatement. got=%T", ifStmt.Consequence.Statements[0])
	}

	if !testIdentifier(t, consequence.Expression, "a") {
		return
	}

	// no else statements
	if ifStmt.Alternative != nil {
		t.Errorf("ifStmt.Alternative.Statements was not nil. got=%v", ifStmt.Alternative)
	}
}

func TestParse_IfElseExpression(t *testing.T) {
	input := `if a < b { a } else { b }`

	lexer := lexer.New(input)
	parser := New(lexer)

	program := parser.ParseProgram()
	checkParserErrors(t, parser)

	if len(program.Statements) != 1 {
		t.Fatalf("program.Statements does not contain %d statement, got=%d\n", 1, len(program.Statements))
	}

	stmt, ok := program.Statements[0].(*ast.ExpressionStatement)
	if !ok {
		t.Fatalf("program.Statements[0] is not ast.ExpressionStatement. got=%T", program.Statements[0])
	}

	// if
	ifStmt, ok := stmt.Expression.(*ast.IfExpression)
	if !ok {
		t.Errorf("expression is not ast.IfExpression. got=%T", ifStmt)
	}

	// condition (a < b)
	condition, ok := ifStmt.Condition.(*ast.InfixExpression)
	if !ok {
		t.Fatalf("condition expression is not ast.InfixExpression, got=%T", condition)
	}

	if !testInfixExpression(t, condition, "a", "<", "b") {
		return
	}

	// consequence { x }
	if len(ifStmt.Consequence.Statements) != 1 {
		t.Fatalf("Consequence.Statements does not contain %d statement, got=%d\n", 1, len(ifStmt.Consequence.Statements))
	}

	consequence, ok := ifStmt.Consequence.Statements[0].(*ast.ExpressionStatement)
	if !ok {
		t.Fatalf("Statements[0] is not ast.ExpressionStatement. got=%T", ifStmt.Consequence.Statements[0])
	}

	if !testIdentifier(t, consequence.Expression, "a") {
		return
	}

	alternative, ok := ifStmt.Alternative.Statements[0].(*ast.ExpressionStatement)
	if !ok {
		t.Fatalf("Statements[0] is not ast.ExpressionStatement. got=%T", ifStmt.Consequence.Statements[0])
	}

	// else statement
	if !testIdentifier(t, alternative.Expression, "b") {
		return
	}
}

func testInfixExpression(t *testing.T, inputExpr ast.Expression, left, operator, right any) bool {
	// validate that the input expression is an ast.Expression

	expr, ok := inputExpr.(*ast.InfixExpression)
	if !ok {
		t.Fatalf("expression is not ast.InfixExpression. got=%T", inputExpr)
	}

	// Left
	switch value := left.(type) {
	case bool:
		return testBooleanLiteral(t, expr.Left, value)
	case int64:
		return testIntegerLiteral(t, expr.Left, value)
	}

	// Root
	if expr.Operator != operator {
		t.Fatalf("expression.Operator is not '%s'. got=%s", operator, expr.Operator)
	}

	// Right
	switch value := right.(type) {
	case bool:
		return testBooleanLiteral(t, expr.Right, value)
	case int64:
		return testIntegerLiteral(t, expr.Right, value)
	}

	return true
}

func testBooleanLiteral(t *testing.T, exp ast.Expression, val bool) bool {
	boolExpr, ok := exp.(*ast.Boolean)
	if !ok {
		t.Fatalf("expression is not ast.Boolean. got=%T", boolExpr)
	}

	if boolExpr.Value != val {
		t.Errorf("boolExpr.Value is not %t. got=%T", val, boolExpr.Value)
	}

	if boolExpr.TokenLiteral() != fmt.Sprintf("%v", boolExpr.Value) {
		t.Errorf("boolExpr.TokenLiteral() is not %t. got=%T", val, boolExpr.Value)
	}

	return true
}

func testIntegerLiteral(t *testing.T, stmt ast.Expression, value int64) (passed bool) {
	intLiteral, ok := stmt.(*ast.IntegerLiteral)
	if !ok {
		t.Errorf("expression is not ast.IntegerLiteral, got=%T", stmt)
		return passed
	}

	if intLiteral.Value != value {
		t.Errorf("integer literal value not %d, got=%d", 5, intLiteral.Value)
		return passed
	}

	if intLiteral.TokenLiteral() != fmt.Sprintf("%d", value) {
		t.Errorf("intLiteral.TokenLiteral() not %d. got=%s", value, intLiteral.TokenLiteral())
		return passed
	}

	passed = true
	return passed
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

func testLiteralExpression(t *testing.T, exp ast.Expression, expected interface{}) bool {
	switch v := expected.(type) {
	case int:
		return testIntegerLiteral(t, exp, int64(v))
	case string:
		return testIdentifier(t, exp, v)
	case bool:
		return testBooleanLiteral(t, exp, v)
	}
	t.Errorf("type of expression not handled. got=%T", exp)
	return false
}

func testIdentifier(t *testing.T, stmt ast.Expression, input string) bool {
	// get the identifier
	ident, ok := stmt.(*ast.Identifier)
	if !ok {
		t.Fatalf("expression is not ast.Identifier, got=%T", stmt)
	}
	if ident.Value != input {
		t.Errorf("ident.Value is not %s. got=%v", input, ident.Value)
	}

	if ident.TokenLiteral() != input {
		t.Errorf("ident.TokenLiteral() is not %s. got=%v", input, ident.Value)
	}

	return true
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
