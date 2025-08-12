package token

type TokenType string

type Token struct {
	Type    TokenType
	Literal string
}

const (
	ILLEGAL = "ILLEGAL"
	EOF     = "EOF"

	//identifiers + literals
	IDENT = "IDENT" //add, foobar, x, y, ...
	INT   = "INT"   //123456
	HEX   = "HEX"
	OCTAL = "OCTAL"
	FLOAT = "FLOAT" // floating point numbers

	//operators
	ASSIGN   = "="
	PLUS     = "+"
	MINUS    = "-"
	ASTERISK = "*"
	SLASH    = "/"

	//Delimiters
	COMMA     = ","
	SEMICOLON = ";"

	LPAREN  = "("
	RPAREN  = ")"
	LBRACE  = "{"
	RBRACE  = "}"
	LSQUARE = "["
	RSQUARE = "]"

	//keywords
	FUNCTION   = "FUNCTION"
	LET        = "LET"
	IF         = "IF"
	ELSE       = "ELSE"
	RETURN     = "RETURN"
	TRUE       = "TRUE"
	FALSE      = "FALSE"
	NIL        = "NIL"
	WHILE      = "WHILE"
	BREAK      = "BREAK"
	CONTINUE   = "CONTINUE"
	FOR        = "FOR"
	FOREACH    = "FOREACH"
	IMPORT     = "IMPORT"
	EXPORT     = "EXPORT"
	AS         = "AS"
	CLASS      = "CLASS"
	NEW        = "NEW"
	THIS       = "THIS"
	STATIC     = "STATIC"
	EXTENDS    = "EXTENDS"
	TRY        = "TRY"
	CATCH      = "CATCH"
	THROW      = "THROW"
	FINALLY    = "FINALLY"
	INSTANCEOF = "INSTANCEOF"
	ENUM       = "ENUM"
)

var keywords = map[string]TokenType{
	"fn":       FUNCTION,
	"let":      LET,
	"if":       IF,
	"else":     ELSE,
	"return":   RETURN,
	"true":     TRUE,
	"false":    FALSE,
	"nil":      NIL,
	"while":    WHILE,
	"break":    BREAK,
	"continue": CONTINUE,
	"for":      FOR,
	"foreach":  FOREACH,
	"import":   IMPORT,
	"export":   EXPORT,
	"as":       AS,
	"class":    CLASS,
	"new":      NEW,
	"this":     THIS,
	"static":   STATIC,
	"extends":  EXTENDS,
	"try":      TRY,
	"catch":    CATCH,
	"throw":    THROW,
	"finally":  FINALLY,
}

func LookupIdent(ident string) TokenType {
	if tok, ok := keywords[ident]; ok {
		return tok
	}
	return IDENT
}
