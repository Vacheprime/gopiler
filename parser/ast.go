package parser

import lx "github.com/Vacheprime/gopiler/lexer"

type Node interface {
	Pos() lx.Position
}

type astNode struct {
	Position lx.Position
}

func (a *astNode) Pos() lx.Position { return a.Position }

type Identifier struct {
	astNode
	Name   string
	SrcDef TypeDef // Source definition of the identifier
}

func (i *Identifier) primary() {}

// 3 types: ArrayDecl, StructDecl, PrimitiveDecl
type TypeDef interface {
	typeDefinition()
}

type NamedTypeDef struct {
	Name string
}

func (ntd NamedTypeDef) typeDefinition() {}

type PrimitiveDef struct {
	PrimType PrimitiveT
}

func (pd *PrimitiveDef) typeDefinition() {}

type ArrayDef struct {
	ElemType TypeDef // Data type of the elements of the array
	Size     Expr    // Expression computing the size of the array
}

func (ad ArrayDef) typeDefinition() {}

type StructDef struct {
	Name   string
	Fields []*VarDecl
}

func (sd StructDef) typeDefinition() {}

type FuncDef struct {
	Name       string
	ReturnType TypeDef
	Parameters []*VarDecl
	Body       int // Body statements
}

func (fd FuncDef) typeDefinition() {}

type VarDecl struct {
	astNode
	VarType    TypeDef
	Identifier *Identifier
	Expr       Expr
}

// Expr interface used to represent expression nodes.
type Expr interface {
	expr()
}

type BinaryExpr struct {
	LeftOperand  Expr
	Operator     lx.TokenType
	RightOperand Expr
}

func (be BinaryExpr) expr() {}

type UnaryExpr struct {
	Operator lx.TokenType
	Operand  Expr
}

func (ue UnaryExpr) expr() {}

type ValueLiteralExpr struct {
	ValueType *PrimitiveDef
	Value     string
}

func (vle ValueLiteralExpr) expr() {}

type VarExpr struct {
	Identifier *Identifier
	Fields     []*Identifier // For struct's member fields if any.
}

func (ve VarExpr) expr() {}

type FuncCallExpr struct {
	Identifier *Identifier
	Arguments  []Expr
}

func (fce FuncCallExpr) expr() {}
