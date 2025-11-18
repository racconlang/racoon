package ast

import (
	"kompyla/token"
	"testing"
)

func TestNode_String(t *testing.T) {

	// let lang = "come"
	program := &Program{
		Statements: []Statement{
			&LetStatement{
				Token: token.Token{Type: token.LET, Literal: "let"},
				Name: &Identifier{
					Token: token.Token{Type: token.IDENT, Literal: "lang"},
					Value: "lang",
				},
				Value: &Identifier{
					Token: token.Token{Type: token.IDENT, Literal: "come"},
					Value: "come",
				},
			},
		},
	}

	if program.String() != "let lang = come;" {
		t.Errorf("program.String() wrong. got=%q", program.String())
	}
}
