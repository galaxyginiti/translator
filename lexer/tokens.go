package lexer

// TokenType — тип лексемы. Номер лексемы используется в КС-грамматике
// и в таблице синтаксического анализа.
type TokenType int

const (
	// --- служебные ---
	TOK_EOF     TokenType = iota // 0  — конец входа
	TOK_ERROR                    // 1  — ошибочная лексема
	TOK_NEWLINE                  // 2  — перевод строки (используется внутренне)

	// --- литералы и идентификаторы ---
	TOK_IDENT  // 3  — идентификатор (переменная)
	TOK_INT    // 4  — целочисленная константа
	TOK_REAL   // 5  — вещественная константа
	TOK_STRING // 6  — строковый литерал '...' (только в write)

	// --- ключевые слова ---
	TOK_IF    // 7  — if
	TOK_THEN  // 8  — then
	TOK_ELSE  // 9  — else
	TOK_END   // 10 — end
	TOK_WHILE // 11 — while
	TOK_DO    // 12 — do
	TOK_READ  // 13 — read
	TOK_WRITE // 14 — write
	TOK_ARRAY // 15 — array (объявление массива: array a[10])

	// --- операторы и пунктуация ---
	TOK_ASSIGN // 16 — :=
	TOK_PLUS   // 17 — +
	TOK_MINUS  // 18 — -
	TOK_MUL    // 19 — *
	TOK_DIV    // 20 — /
	TOK_LPAREN // 21 — (
	TOK_RPAREN // 22 — )
	TOK_LBRACK // 23 — [
	TOK_RBRACK // 24 — ]
	TOK_SEMI   // 25 — ;
	TOK_COMMA  // 26 — ,

	// --- сравнения ---
	TOK_LT // 27 — <
	TOK_GT // 28 — >
	TOK_LE // 29 — <=
	TOK_GE // 30 — >=
	TOK_EQ // 31 — =
	TOK_NE // 32 — <>
)

// tokenNames — для диагностики и отладки.
var tokenNames = map[TokenType]string{
	TOK_EOF: "EOF", TOK_ERROR: "ERROR", TOK_NEWLINE: "NEWLINE",
	TOK_IDENT: "IDENT", TOK_INT: "INT", TOK_REAL: "REAL", TOK_STRING: "STRING",
	TOK_IF: "IF", TOK_THEN: "THEN", TOK_ELSE: "ELSE", TOK_END: "END",
	TOK_WHILE: "WHILE", TOK_DO: "DO",
	TOK_READ: "READ", TOK_WRITE: "WRITE", TOK_ARRAY: "ARRAY",
	TOK_ASSIGN: ":=", TOK_PLUS: "+", TOK_MINUS: "-", TOK_MUL: "*", TOK_DIV: "/",
	TOK_LPAREN: "(", TOK_RPAREN: ")", TOK_LBRACK: "[", TOK_RBRACK: "]",
	TOK_SEMI: ";", TOK_COMMA: ",",
	TOK_LT: "<", TOK_GT: ">", TOK_LE: "<=", TOK_GE: ">=", TOK_EQ: "=", TOK_NE: "<>",
}

// String — имя лексемы.
func (t TokenType) String() string {
	if s, ok := tokenNames[t]; ok {
		return s
	}
	return "?"
}

// Number — номер лексемы (для отчётности).
func (t TokenType) Number() int { return int(t) }

// Token — экземпляр лексемы.
type Token struct {
	Type   TokenType
	Lexeme string  // исходное написание (текст)
	Value  float64 // числовое значение (для INT/REAL)
	Line   int     // номер строки (1-based)
	Col    int     // номер символа в строке (1-based)
}

// keywords — таблица ключевых слов: после распознавания идентификатора
// проверяем, не является ли он ключевым словом.
var keywords = map[string]TokenType{
	"if":    TOK_IF,
	"then":  TOK_THEN,
	"else":  TOK_ELSE,
	"end":   TOK_END,
	"while": TOK_WHILE,
	"do":    TOK_DO,
	"read":  TOK_READ,
	"write": TOK_WRITE,
	"array": TOK_ARRAY,
}
