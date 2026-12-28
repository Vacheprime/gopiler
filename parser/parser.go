package parser

import (
	"errors"
	"fmt"
	"io"

	lx "github.com/Vacheprime/gopiler/lexer"
)

type Parser struct {
	lexer lx.TokenStream
}

func (p *Parser) nextToken() (tk lx.Token, err error) {
	tk, err = p.lexer.NextToken()
	if err == nil {
		return tk, nil
	}
	if errors.Is(err, io.EOF) {
		return tk, NewSyntaxErr(err, "EOF", tk.Pos.Line, tk.Pos.Col)
	}
	return tk, NewSyntaxErr(err, "Unexpected IO error.", tk.Pos.Line, tk.Pos.Col)
}

func (p *Parser) peekToken(idx int) (tk lx.Token, err error) {
	tk, err = p.lexer.PeekToken(idx)
	if err == nil {
		return tk, nil
	}
	if errors.Is(err, io.EOF) {
		return tk, NewSyntaxErr(err, "EOF", tk.Pos.Line, tk.Pos.Col)
	}
	return tk, NewSyntaxErr(err, "Unexpected IO error.", tk.Pos.Line, tk.Pos.Col)
}

func NewParser(ts lx.TokenStream) Parser {
	return Parser{lexer: ts}
}

func (p *Parser) matchToken(tkType lx.TokenType) (tk *lx.Token, err error) {
	next, err := p.nextToken()
	if err != nil {
		return nil, err
	}
	if next.TkType != tkType {
		msg := fmt.Sprintf("Expected token type '%s', but got '%s'.", lx.TkTypeToString[tkType], lx.TkTypeToString[next.TkType])
		return nil, NewSyntaxErr(ErrUnexpectedToken, msg, next.Pos.Line, next.Pos.Col)
	}
	return &next, nil
}

func (p *Parser) ParseVarDeclaration() (node *VarDecl, err error) {
	typeDef, err := p.ParseTypeDeclaration()
	if err != nil {
		return nil, err
	}
	ident, err := p.ParseIdentifier()
	if err != nil {
		return nil, err
	}
	ident.SrcDef = typeDef // Assign type to identifier.
	_, err = p.matchToken(lx.ASSIGNMENT)
	if err != nil {
		return nil, err
	}
	expr, err := p.ParseExpr()
	if err != nil {
		return nil, err
	}
	return &VarDecl{
		VarType:    typeDef,
		Identifier: ident,
		Expr:       expr,
	}, nil
}

func (p *Parser) ParseFuncDeclaration() (node *FuncDef)

func (p *Parser) ParseTypeDeclaration() (typeDef TypeDef, err error) {
	curr, err := p.nextToken()
	if err != nil {
		return nil, err
	}

	if lx.IsPrimitiveDataType(curr.TkType) {
		typeDef = &PrimitiveDef{PrimType: PrimitiveT(curr.TkType)}
	} else if curr.TkType == lx.IDENTIFIER {
		typeDef = &NamedTypeDef{Name: curr.Repr}
	} else {
		return nil, ErrUnexpectedToken
	}

	next, err := p.peekToken(0)
	if err != nil {
		return nil, err
	}
	if next.TkType == lx.LEFT_BRACKET {
		arrDef, err := p.ParseArrayType()
		if err != nil {
			return nil, err
		}
		arrDef.ElemType = typeDef
		typeDef = arrDef
	}
	return typeDef, nil
}

func (p *Parser) ParseArrayType() (node *ArrayDef, err error) {
	_, err = p.matchToken(lx.LEFT_BRACKET)
	if err != nil {
		return nil, err
	}
	next, err := p.peekToken(0)
	if err != nil {
		return nil, err
	}
	var expr Expr
	if next.TkType != lx.RIGHT_BRACKET {
		expr, err = p.ParseExpr()
		if err != nil {
			return nil, err
		}
	}
	_, err = p.matchToken(lx.RIGHT_BRACKET)
	if err != nil {
		return nil, err
	}
	return &ArrayDef{ElemType: nil, Size: expr}, nil
}

func (p *Parser) ParseIdentifier() (node *Identifier, err error) {
	idenTk, err := p.matchToken(lx.IDENTIFIER)
	if err != nil {
		return nil, err
	}
	return &Identifier{
		astNode: astNode{Position: idenTk.Pos},
		Name:    idenTk.Repr,
		SrcDef:  nil, // Identifier with no definition yet.
	}, nil
}

func (p *Parser) ParseExpr() (node Expr, err error) {
	expr, err := p.ParseFactor()
	if err != nil {
		return nil, err
	}
	for {
		next, err := p.peekToken(0)
		if err != nil {
			return nil, err
		}
		if !(next.TkType == lx.SUM || next.TkType == lx.SUBTRACTION) {
			break
		}
		p.nextToken()
		nextExpr, err := p.ParseFactor()
		if err != nil {
			return nil, err
		}
		expr = &BinaryExpr{LeftOperand: expr, Operator: next.TkType, RightOperand: nextExpr}
	}
	return expr, nil
}

func (p *Parser) ParseFactor() (factor Expr, err error) {
	factor, err = p.ParsePower()
	if err != nil {
		return nil, err
	}
	for {
		next, err := p.peekToken(0)
		if err != nil {
			return nil, err
		}
		if !(next.TkType == lx.MULTIPLICATION || next.TkType == lx.DIVISION) {
			break
		}
		p.nextToken()
		nextFactor, err := p.ParsePower()
		if err != nil {
			return nil, err
		}
		factor = &BinaryExpr{LeftOperand: factor, Operator: next.TkType, RightOperand: nextFactor}
	}
	return factor, nil
}

func (p *Parser) ParsePower() (power Expr, err error) {
	power, err = p.ParsePrimary()
	if err != nil {
		return nil, err
	}
	next, err := p.peekToken(0)
	if err != nil {
		return nil, err
	}
	if next.TkType == lx.EXPO {
		p.nextToken() // consume ^
		power = &BinaryExpr{LeftOperand: power, Operator: next.TkType, RightOperand: nil}
		rightPower, err := p.ParsePower()
		if err != nil {
			return nil, err
		}
		if binExpr, ok := power.(*BinaryExpr); ok {
			binExpr.RightOperand = rightPower
		}
	}

	return power, nil
}

func (p *Parser) ParsePrimary() (primary Expr, err error) {
	next, err := p.peekToken(0)
	if err != nil {
		return nil, err
	}
	tkType := next.TkType
	switch {
	case tkType == lx.LEFT_PAREN:
		return p.ParseParenExpr()
	case tkType == lx.IDENTIFIER:
		return p.ParseVarOrCall()
	case lx.IsValueLiteral(tkType):
		p.nextToken()
		primT := &PrimitiveDef{PrimType: LiteralToPrimitive[tkType]}
		return &ValueLiteralExpr{ValueType: primT, Value: next.Repr}, nil
	default:
		return nil, ErrUnexpectedToken
	}
}

func (p *Parser) ParseParenExpr() (expr Expr, err error) {
	_, err = p.matchToken(lx.LEFT_PAREN)
	if err != nil {
		return nil, err
	}
	expr, err = p.ParseExpr()
	if err != nil {
		return nil, err
	}
	_, err = p.matchToken(lx.RIGHT_PAREN)
	if err != nil {
		return nil, err
	}
	return expr, err
}

func (p *Parser) ParseVarOrCall() (expr Expr, err error) {
	ident, err := p.ParseIdentifier()
	if err != nil {
		return nil, err
	}
	next, err := p.peekToken(0)
	if err != nil {
		return nil, err
	}
	// Parse as func call
	if next.TkType == lx.LEFT_PAREN {
		p.nextToken() // Consume
		args := []Expr{}
		next, err = p.peekToken(0)
		if err != nil {
			return nil, err
		}
		for next.TkType != lx.RIGHT_PAREN {
			expr, err := p.ParseExpr()
			if err != nil {
				return nil, err
			}
			args = append(args, expr)
			next, err = p.nextToken()
			if err != nil {
				return nil, err
			}
			if next.TkType != lx.RIGHT_PAREN && next.TkType != lx.COMMA {
				msg := fmt.Sprintf("Expected comma or closing parenthesis, not %s", lx.TkTypeToString[next.TkType])
				return nil, &SyntaxError{Cause: nil, Message: msg, Line: next.Pos.Line, Col: next.Pos.Col}
			}
		}
		return &FuncCallExpr{Identifier: ident, Arguments: args}, nil
	} else if next.TkType == lx.PERIOD {
		p.nextToken()
		fields := []*Identifier{}
		for {
			ident, err := p.ParseIdentifier()
			if err != nil {
				return nil, err
			}
			fields = append(fields, ident)

			next, err = p.peekToken(0)
			if err != nil {
				return nil, err
			}
			if next.TkType != lx.PERIOD {
				break
			}
		}
		return &VarExpr{Identifier: ident, Fields: fields}, nil
	}
	return &VarExpr{Identifier: ident, Fields: []*Identifier{}}, nil
}
