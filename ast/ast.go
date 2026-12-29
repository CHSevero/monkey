package ast

import "monkey/token"

type Node interface {
	TokenLiteral() string
}

type Statemet interface {
	Node
	StatemetNode()
}

type Expression interface {
	Node
	ExpressionNode()
}

type Program struct {
	Statemets []Statemet
}

func (p *Program) TokenLiteral() string {
	if len(p.Statemets) > 0 {
		return p.Statemets[0].TokenLiteral()
	} else {
		return ""
	}
}

type LetStatement struct {
	Token token.Token // the token.LET token
	Name  *Identifier
	Value Expression
}

func (ls *LetStatement) statementNode()       {}
func (ls *LetStatement) TokenLiteral() string { return ls.Token.Literal }

type Identifier struct {
	Token token.Token // the token.IDENT token
	Value string
}

func (i *Identifier) expressionNode()      {}
func (i *Identifier) TakenLiteral() string { return i.Token.Literal }
