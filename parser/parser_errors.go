package parser

import (
	"errors"
	"fmt"
)

var (
	ErrUnexpectedToken error = errors.New("Unexpected token.")
	ErrUndefinedIdent        = errors.New("Identifier is undefined.")
)

type SyntaxError struct {
	Cause   error // Underlying error
	Message string
	Line    int
	Col     int
}

func (se *SyntaxError) Error() string {
	return fmt.Sprintf("Syntax Error (line %d, col %d): %s", se.Line, se.Col, se.Message)
}

func (se *SyntaxError) Unwrap() error {
	return se.Cause
}

func NewSyntaxErr(cause error, msg string, line int, col int) *SyntaxError {
	return &SyntaxError{Cause: cause, Message: msg, Line: line, Col: col}
}

func NewUnexpectedTokenErr()
