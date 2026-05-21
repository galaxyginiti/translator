package parser

import (
	"translator/lexer"
)

// =============================================================================
// ТАБЛИЦА РАЗБОРА
// =============================================================================
//
// parseTable[нетерминал][токен] = правая часть правила (срез символов).
// Если для пары (нетерминал, токен) правила нет — синтаксическая ошибка.
//
// Грамматика записана в нестрогой нормальной форме Грейбах: каждое правило
// либо начинается с терминала, либо ε. Это даёт LL(1) без рекурсии.
//
// Семантические действия (SEM_*) встроены прямо в правые части. Они
// потребляют значения из semStack и пополняют выходную ОПС.
//
// =============================================================================

type rule []Symbol

// для удобства: типизированный ключ — (NT, токен)
type ptKey struct {
	nt  Symbol
	tok lexer.TokenType
}

var parseTable map[ptKey]rule

// init заполняет таблицу разбора.
// Пояснения к правилам см. в docs/grammar.md.
func init() {
	parseTable = make(map[ptKey]rule)

	add := func(nt Symbol, tok lexer.TokenType, r rule) {
		parseTable[ptKey{nt, tok}] = r
	}

	// === Program ===
	// Program → StmtList EOF
	for _, t := range firstStmtList {
		add(NT_PROGRAM, t, rule{NT_STMT_LIST, Symbol(lexer.TOK_EOF)})
	}
	// Программа может быть пустой? Нет — должна быть хотя бы одна инструкция.

	// === StmtList → Stmt StmtList'   (точка с запятой — разделитель)
	// === StmtList' → ; Stmt StmtList' | ;  | ε
	//
	// «;» необязателен перед концом блока (END / ELSE / EOF).
	// Чтобы остаться LL(1), при виде ';' заглядываем на след. токен через
	// два правила: одно для случая «; <Stmt> ...», другое для «;» как
	// финального терминатора.  Реализуем так: после ';' если идёт <Stmt> —
	// продолжаем, иначе — (ε), т.е. ';' перед END/ELSE/EOF просто потребляется.
	for _, t := range firstStmt {
		add(NT_STMT_LIST, t, rule{NT_STMT, NT_STMT_LIST_T})
	}
	// StmtList' → ; StmtList'_2
	add(NT_STMT_LIST_T, lexer.TOK_SEMI, rule{
		Symbol(lexer.TOK_SEMI), NT_STMT_LIST_T,
	})
	// StmtList' → ε  (на FOLLOW: EOF, ELSE, END)
	for _, t := range []lexer.TokenType{lexer.TOK_EOF, lexer.TOK_ELSE, lexer.TOK_END} {
		add(NT_STMT_LIST_T, t, rule{}) // ε
	}
	// StmtList' → Stmt StmtList'   (после ';' встретили начало новой инструкции)
	for _, t := range firstStmt {
		add(NT_STMT_LIST_T, t, rule{NT_STMT, NT_STMT_LIST_T})
	}

	// === Stmt ===
	// Stmt → IDENT  AssignTail
	add(NT_STMT, lexer.TOK_IDENT, rule{
		Symbol(lexer.TOK_IDENT), SEM_PUSH_VAR, NT_ASSIGN_TAIL,
	})
	// Stmt → READ  ( IDENT )            (чтение в простую переменную)
	// Для массивного элемента: READ ( IDENT [ Expr ] )
	add(NT_STMT, lexer.TOK_READ, rule{
		Symbol(lexer.TOK_READ), Symbol(lexer.TOK_LPAREN),
		Symbol(lexer.TOK_IDENT), SEM_PUSH_VAR, NT_LVAL_INDEX_TAIL,
		SEM_OP_READ, Symbol(lexer.TOK_RPAREN),
	})
	// Stmt → WRITE ( WriteArg WriteTail ) { WRITELN }
	add(NT_STMT, lexer.TOK_WRITE, rule{
		Symbol(lexer.TOK_WRITE), Symbol(lexer.TOK_LPAREN),
		NT_WRITE_ARG, NT_WRITE_TAIL, Symbol(lexer.TOK_RPAREN),
		SEM_OP_WRITELN,
	})
	// Stmt → IF Cond THEN StmtList IfTail
	add(NT_STMT, lexer.TOK_IF, rule{
		Symbol(lexer.TOK_IF), NT_COND, SEM_IF_AFTER_COND,
		Symbol(lexer.TOK_THEN), NT_STMT_LIST, NT_IF_TAIL,
	})
	// Stmt → WHILE { запомнить начало } Cond { JZ end } DO StmtList END { JMP begin; патч end }
	add(NT_STMT, lexer.TOK_WHILE, rule{
		Symbol(lexer.TOK_WHILE), SEM_WHILE_BEGIN,
		NT_COND, SEM_WHILE_AFTER_COND,
		Symbol(lexer.TOK_DO), NT_STMT_LIST, Symbol(lexer.TOK_END), SEM_WHILE_END,
	})
	// Stmt → ARRAY IDENT [ Expr ]
	add(NT_STMT, lexer.TOK_ARRAY, rule{
		Symbol(lexer.TOK_ARRAY),
		Symbol(lexer.TOK_IDENT), SEM_PUSH_VAR,
		Symbol(lexer.TOK_LBRACK), NT_EXPR, Symbol(lexer.TOK_RBRACK),
		SEM_OP_DECL,
	})

	// === AssignTail ===
	// AssignTail → := Expr
	add(NT_ASSIGN_TAIL, lexer.TOK_ASSIGN, rule{
		Symbol(lexer.TOK_ASSIGN), NT_EXPR, SEM_OP_ASSIGN,
	})
	// AssignTail → [ Expr ] := Expr
	add(NT_ASSIGN_TAIL, lexer.TOK_LBRACK, rule{
		Symbol(lexer.TOK_LBRACK), NT_EXPR, Symbol(lexer.TOK_RBRACK), SEM_OP_INDEX,
		Symbol(lexer.TOK_ASSIGN), NT_EXPR, SEM_OP_ASSIGN,
	})

	// === LvalIdxTail (для read(x) и read(a[i])) ===
	// LvalIdxTail → ε
	for _, t := range []lexer.TokenType{lexer.TOK_RPAREN, lexer.TOK_COMMA} {
		add(NT_LVAL_INDEX_TAIL, t, rule{}) // ε
	}
	// LvalIdxTail → [ Expr ] (выдаёт INDEX)
	add(NT_LVAL_INDEX_TAIL, lexer.TOK_LBRACK, rule{
		Symbol(lexer.TOK_LBRACK), NT_EXPR, Symbol(lexer.TOK_RBRACK), SEM_OP_INDEX,
	})

	// === IfTail ===
	add(NT_IF_TAIL, lexer.TOK_ELSE, rule{
		SEM_IF_AFTER_THEN,
		Symbol(lexer.TOK_ELSE), NT_STMT_LIST,
		Symbol(lexer.TOK_END), SEM_IF_END,
	})
	add(NT_IF_TAIL, lexer.TOK_END, rule{
		Symbol(lexer.TOK_END), SEM_IF_NO_ELSE,
	})

	// === WriteArg ===
	// WriteArg → STRING { WRITE_STR }   (вывод текста)
	add(NT_WRITE_ARG, lexer.TOK_STRING, rule{
		Symbol(lexer.TOK_STRING), SEM_OP_WRITE_STR,
	})
	// WriteArg → Expr { WRITE }        (вывод числа)
	for _, t := range firstExpr {
		add(NT_WRITE_ARG, t, rule{NT_EXPR, SEM_OP_WRITE})
	}

	// === WriteTail → , WriteArg WriteTail | ε ===
	add(NT_WRITE_TAIL, lexer.TOK_COMMA, rule{
		Symbol(lexer.TOK_COMMA), NT_WRITE_ARG, NT_WRITE_TAIL,
	})
	add(NT_WRITE_TAIL, lexer.TOK_RPAREN, rule{}) // ε

	// === IfTail ===
	for _, t := range firstExpr {
		add(NT_COND, t, rule{NT_EXPR, NT_REL_OP, NT_EXPR, SEM_OP_REL})
	}

	// === RelOp ===
	add(NT_REL_OP, lexer.TOK_LT, rule{Symbol(lexer.TOK_LT)})
	add(NT_REL_OP, lexer.TOK_GT, rule{Symbol(lexer.TOK_GT)})
	add(NT_REL_OP, lexer.TOK_LE, rule{Symbol(lexer.TOK_LE)})
	add(NT_REL_OP, lexer.TOK_GE, rule{Symbol(lexer.TOK_GE)})
	add(NT_REL_OP, lexer.TOK_EQ, rule{Symbol(lexer.TOK_EQ)})
	add(NT_REL_OP, lexer.TOK_NE, rule{Symbol(lexer.TOK_NE)})

	// === Expr → Term Expr' ===
	for _, t := range firstExpr {
		add(NT_EXPR, t, rule{NT_TERM, NT_EXPR_T})
	}
	// Expr' → + Term {ADD} Expr'  |  - Term {SUB} Expr'  |  ε
	add(NT_EXPR_T, lexer.TOK_PLUS, rule{
		Symbol(lexer.TOK_PLUS), NT_TERM, SEM_OP_ADD, NT_EXPR_T,
	})
	add(NT_EXPR_T, lexer.TOK_MINUS, rule{
		Symbol(lexer.TOK_MINUS), NT_TERM, SEM_OP_SUB, NT_EXPR_T,
	})
	for _, t := range followExpr {
		add(NT_EXPR_T, t, rule{}) // ε
	}

	// === Term → Fact Term' ===
	for _, t := range firstFact {
		add(NT_TERM, t, rule{NT_FACT, NT_TERM_T})
	}
	add(NT_TERM_T, lexer.TOK_MUL, rule{
		Symbol(lexer.TOK_MUL), NT_FACT, SEM_OP_MUL, NT_TERM_T,
	})
	add(NT_TERM_T, lexer.TOK_DIV, rule{
		Symbol(lexer.TOK_DIV), NT_FACT, SEM_OP_DIV, NT_TERM_T,
	})
	for _, t := range followTerm {
		add(NT_TERM_T, t, rule{}) // ε
	}

	// === Fact ===
	// Fact → ( Expr )
	add(NT_FACT, lexer.TOK_LPAREN, rule{
		Symbol(lexer.TOK_LPAREN), NT_EXPR, Symbol(lexer.TOK_RPAREN),
	})
	// Fact → INT | REAL
	add(NT_FACT, lexer.TOK_INT, rule{
		Symbol(lexer.TOK_INT), SEM_PUSH_NUM,
	})
	add(NT_FACT, lexer.TOK_REAL, rule{
		Symbol(lexer.TOK_REAL), SEM_PUSH_NUM,
	})
	// Fact → IDENT FactIdTail
	add(NT_FACT, lexer.TOK_IDENT, rule{
		Symbol(lexer.TOK_IDENT), SEM_PUSH_VAR, NT_FACT_ID_TAIL,
	})
	// Fact → - Fact
	add(NT_FACT, lexer.TOK_MINUS, rule{
		Symbol(lexer.TOK_MINUS), NT_FACT, SEM_OP_NEG,
	})

	// FactIdTail → [ Expr ] {INDEX} {RVAL}  |  ε {RVAL}
	add(NT_FACT_ID_TAIL, lexer.TOK_LBRACK, rule{
		Symbol(lexer.TOK_LBRACK), NT_EXPR, Symbol(lexer.TOK_RBRACK),
		SEM_OP_INDEX, SEM_OP_RVAL,
	})
	for _, t := range followFact {
		add(NT_FACT_ID_TAIL, t, rule{SEM_OP_RVAL}) // ε + RVAL
	}
}

// FIRST/FOLLOW множества (вычислены вручную, грамматика стабильная).
var (
	firstExpr = []lexer.TokenType{
		lexer.TOK_LPAREN, lexer.TOK_IDENT, lexer.TOK_INT, lexer.TOK_REAL, lexer.TOK_MINUS,
	}
	firstFact = firstExpr

	// FOLLOW(Expr') = всё, что может стоять после Expr:
	//   ) ] ; THEN DO , = < > <= >= <> END ELSE EOF
	//   END/ELSE — потому что ';' перед END/ELSE необязателен,
	//   и выражение в правой части присваивания может оказаться прямо перед ними.
	followExpr = []lexer.TokenType{
		lexer.TOK_RPAREN, lexer.TOK_RBRACK, lexer.TOK_SEMI,
		lexer.TOK_THEN, lexer.TOK_DO, lexer.TOK_COMMA,
		lexer.TOK_LT, lexer.TOK_GT, lexer.TOK_LE, lexer.TOK_GE, lexer.TOK_EQ, lexer.TOK_NE,
		lexer.TOK_END, lexer.TOK_ELSE,
		lexer.TOK_EOF,
	}
	// FOLLOW(Term') = FOLLOW(Expr') ∪ {+, -}
	followTerm = append([]lexer.TokenType{
		lexer.TOK_PLUS, lexer.TOK_MINUS,
	}, followExpr...)
	// FOLLOW(Fact) = FOLLOW(Term') ∪ {*, /}
	followFact = append([]lexer.TokenType{
		lexer.TOK_MUL, lexer.TOK_DIV,
	}, followTerm...)

	firstStmt = []lexer.TokenType{
		lexer.TOK_IDENT, lexer.TOK_READ, lexer.TOK_WRITE,
		lexer.TOK_IF, lexer.TOK_WHILE, lexer.TOK_ARRAY,
	}
	firstStmtList = firstStmt
)
