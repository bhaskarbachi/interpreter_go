package token

const (
	// key words
	LET      = "LET"
	FUNCTION = "FUNCTION"
	IF       = "IF"
	ELSE     = "ELSE"
	TRUE     = "TRUE"
	FALSE    = "FALSE"
	RETURN   = "RETURN"

	// identifies like variable names
	IDENT = "IDENT"

	// literals
	INT = "INT"

	// delimiters
	COMMA     = ","
	SEMICOLON = ";"
	LPAREN    = "("
	RPAREN    = ")"
	LBRACE    = "{"
	RBRACE    = "}"

	// operators
	ASSIGN   = "="
	PLUS     = "+"
	MINUS    = "-"
	ASTERISK = "*"
	SLASH    = "/"
	BANG     = "!"

	LT = "<"
	GT = ">"

	EQ     = "=="
	NOT_EQ = "!="

	// unkown token
	ILLEGAL = "ILLEGAL"
	// end of file
	EOF = "EOF"
)

var keywords = map[string]TokenType{
	"let": LET, "fn": FUNCTION, "if": IF, "else": ELSE, "true": TRUE, "false": FALSE, "return": RETURN,
}

func LookupIdent(ident string) TokenType {
	if tok, ok := keywords[ident]; ok {
		return tok
	}
	return IDENT
}

type TokenType string

type Token struct {
	Type    TokenType // type of token(chooses string instad of number or byte for easy debug)
	Literal string    // exact text from source code
}
