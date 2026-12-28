grammar myLang;

// Lexer rules

SEMI_COLON: ';' ;
LEFT_PAREN : '(' ;
RIGHT_PAREN : ')' ;
LEFT_CURLY : '{' ;
RIGHT_CURLY : '}' ;
IF : 'if' ;
SUM : '+' ;
SUBTRACTION: '-' ;
MULTIPLICATION: '*' ;
DIVISION: '/' ;
FLOAT : [0-9]+[.][0-9]+ ;
INTEGER : [0-9]+ ;
EXPO: '^' ;
ASSIGNMENT : '=' ;
EQUALS : '==' ;
GREATER_THAN : '>' ;
LESS_THAN : '<' ;
GREATER_EQ_THAN : '>=' ;
LESS_EQ_THAN : '<=' ;
COMMA: ',' ;
DTYPE_INT : 'int' ;
DTYPE_FLOAT : 'float' ;
FUNCTION : 'function' ;
IDENTIFIER : [a-zA-Z][a-zA-Z0-9_]* ;

NEWLINE : '\r'? '\n' -> skip ;
WHITESPACE : [ \t\f]+ -> skip ;

// Parser rules
program : 
    (statement* | func_declaration*) 
    EOF;

statement : 
    var_declaration SEMI_COLON
    | func_call SEMI_COLON
    | if_stmt
    ;

block :
    LEFT_CURLY statement* RIGHT_CURLY
    ;

var_declaration : type_declaration IDENTIFIER ASSIGNMENT expr;
func_declaration : FUNCTION type_declaration IDENTIFIER LEFT_PAREN arg_list? RIGHT_PAREN block ; 
if_stmt : IF condition block (ELSE IF condition block)* (ELSE block)?;

condition : expr comparison expr ;

// Precedence
expr : 
    factor ((SUM | SUBTRACTION) factor)*
    ;

factor :
    power ((MULTIPLICATION | DIVISION) power)*
    ;

power :
    primary (EXPO power)?
    ;

primary:
    IDENTIFIER primary_func_call_suffix?
    | value_literal
    | LEFT_PAREN expr RIGHT_PAREN
    ;

primary_func_call_suffix:
    LEFT_PAREN arg_list? RIGHT_PAREN
    ;

arg_list:
    expr (COMMA expr)*
    ;

func_call : IDENTIFIER LEFT_PAREN arg_list? RIGHT_PAREN ;
comparison : EQUALS | GREATER_THAN | GREATER_EQ_THAN | LESS_THAN | LESS_EQ_THAN ;
type_declaration : DTYPE_INT | DTYPE_FLOAT | IDENTIFIER;
value_literal : INTEGER | FLOAT ;
