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
	TOK_IDENT // 3  — идентификатор (переменная)
	TOK_INT   // 4  — целочисленная константа
	TOK_REAL  // 5  — вещественная константа

	// --- ключевые слова ---
	TOK_IF    // 6  — if
	TOK_THEN  // 7  — then
	TOK_ELSE  // 8  — else
	TOK_END   // 9  — end
	TOK_WHILE // 10 — while
	TOK_DO    // 11 — do
	TOK_READ  // 12 — read
	TOK_WRITE // 13 — write
	TOK_ARRAY // 14 — array (объявление массива: array a[10])

	// --- операторы и пунктуация ---
	TOK_ASSIGN // 15 — :=
	TOK_PLUS   // 16 — +
	TOK_MINUS  // 17 — -
	TOK_MUL    // 18 — *
	TOK_DIV    // 19 — /
	TOK_LPAREN // 20 — (
	TOK_RPAREN // 21 — )
	TOK_LBRACK // 22 — [
	TOK_RBRACK // 23 — ]
	TOK_SEMI   // 24 — ;
	TOK_COMMA  // 25 — ,

	// --- сравнения ---
	TOK_LT // 26 — <
	TOK_GT // 27 — >
	TOK_LE // 28 — <=
	TOK_GE // 29 — >=
	TOK_EQ // 30 — =
	TOK_NE // 31 — <>
)

// tokenNames — для диагностики и отладки.
var tokenNames = map[TokenType]string{
	TOK_EOF: "EOF", TOK_ERROR: "ERROR", TOK_NEWLINE: "NEWLINE",
	TOK_IDENT: "IDENT", TOK_INT: "INT", TOK_REAL: "REAL",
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
