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
	SrcDef *TypeDef
}

func (i *Identifier) primary() {}

// 3 types: ArrayDecl, StructDecl, PrimitiveDecl
type TypeDef interface {
	typeDefinition()
}

type PrimitiveDef struct {
	PrimType PrimitiveT
	Value    string
}

func (pd PrimitiveDef) typeDefinition() {}

type ArrayDef struct {
	ElemType *TypeDef // Data type of the elements of the array
	size     *Expr    // Expression computing the size of the array
}

func (ad ArrayDef) typeDefinition() {}

type StructDef struct {
	Name   string
	Fields []*VarDecl
}

func (sd StructDef) typeDefinition() {}

type FuncDef struct {
	Name       string
	ReturnType *TypeDef
	Parameters []*VarDecl
	Body       int // Body statements
}

func (fd FuncDef) typeDefinition() {}

type VarDecl struct {
	astNode
	VarType    *TypeDef
	Identifier *Identifier
	Expr       *Expr
}

type Expr struct {
	astNode
	LeftOperand  *Factor
	Operator     AdditionOperator
	RightOperand *Factor
}

type FuncCall struct {
	astNode
	Identifier *Identifier
	Args       *ArgList
}
