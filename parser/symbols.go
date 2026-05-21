package parser

import (
	"fmt"

	"translator/lexer"
)

// =============================================================================
// СИНТАКСИЧЕСКИЙ АНАЛИЗАТОР — ТАБЛИЧНЫЙ МАГАЗИННЫЙ АВТОМАТ
// =============================================================================
//
// Реализован как LL(1)-разборщик с таблицей PARSE_TABLE[нетерминал][терминал]
// = правило вывода. Семантические действия — это специальные «нетерминалы»
// со старшим битом, которые при снятии со стека выполняют действие
// генерации ОПС.
//
// Грамматика языка приведена в docs/grammar.md (исходная и преобразованная
// в нестрогую нормальную форму Грейбах).
//
// Магазин (стек) хранит элементы трёх видов:
//   - терминалы (TokenType > 0)
//   - нетерминалы (NT_*, отрицательные значения)
//   - семантические действия (SEM_*, отдельный диапазон)
//
// =============================================================================

// Symbol — элемент магазина. Кодирование:
//   стек хранит int:
//     >=  0 и <  100  : терминал (TokenType)
//     >= 100 и < 200  : нетерминал (NT_xxx)
//     >= 200          : семантическое действие (SEM_xxx)
type Symbol int

const (
	// Нетерминалы
	NT_PROGRAM     Symbol = 100 + iota // <Program>
	NT_STMT_LIST                       // <StmtList>
	NT_STMT_LIST_T                     // хвост списка инструкций
	NT_STMT                            // <Stmt>
	NT_ASSIGN_TAIL                     // после идентификатора в инструкции:
	//                                    либо :=, либо [i]:= — это lvalue-tail
	NT_LVAL_INDEX_TAIL // после '[' E ']': завершение lvalue
	NT_EXPR            // <Expr>  (адд. ур.)
	NT_EXPR_T          // <ExprT> хвост сложений
	NT_TERM            // <Term>  (мульт.)
	NT_TERM_T          // <TermT>
	NT_FACT            // <Fact>
	NT_FACT_ID_TAIL    // после идентификатора-фактора: либо «», либо «[E]»
	NT_COND            // <Cond>  отношение
	NT_REL_OP          // <RelOp>
	NT_IF_TAIL         // после THEN <StmtList>: ELSE ... END  | END
	NT_ARG_LIST        // список аргументов write/read
	NT_WRITE_ARG       // аргумент write: выражение или строковый литерал
	NT_WRITE_TAIL      // хвост списка аргументов write: ( , WriteArg )* 

	// Семантические действия (генерируют элементы ОПС)
	// Каждое действие — отдельный «псевдо-символ». При снятии со стека
	// исполняется. Значения, нужные действию (имя переменной, операция),
	// хранятся в semStack.
	SEM_PUSH_NUM     Symbol = 200 + iota // положить число
	SEM_PUSH_VAR                         // положить имя переменной
	SEM_OP_ADD                           // выдать +
	SEM_OP_SUB                           // выдать -
	SEM_OP_MUL                           // выдать *
	SEM_OP_DIV                           // выдать /
	SEM_OP_NEG                           // унарный минус
	SEM_OP_REL                           // выдать оператор сравнения (по контексту)
	SEM_OP_INDEX                         // выдать []
	SEM_OP_RVAL                          // выдать RVAL
	SEM_OP_ASSIGN                        // выдать :=
	SEM_OP_READ                          // выдать READ
	SEM_OP_WRITE                         // выдать WRITE
	SEM_OP_WRITE_STR                     // выдать WRITE_STR (имя — текст строки)
	SEM_OP_WRITELN                       // выдать WRITELN (перевод строки в конце write(…))
	SEM_OP_DECL                          // выдать DECL для array
	// действия ветвлений: используют labels-стек
	SEM_IF_AFTER_COND     // после Cond: создать m1, выдать L(m1) JZ
	SEM_IF_AFTER_THEN     // после THEN-блока перед ELSE: m1 закрыть, m2 открыть, выдать L(m2) JMP, патчить m1
	SEM_IF_NO_ELSE        // нет ELSE: патчим m1 на текущую позицию
	SEM_IF_END            // конец IF: патчим m2 на текущую позицию
	SEM_WHILE_BEGIN       // запомнить начало цикла
	SEM_WHILE_AFTER_COND  // после Cond: создать m_end, выдать L(m_end) JZ
	SEM_WHILE_END         // выдать L(m_begin) JMP, патчить m_end
)

// =============================================================================
// Имена символов — для отладочной печати
// =============================================================================
var symName = map[Symbol]string{
	NT_PROGRAM:        "Program",
	NT_STMT_LIST:      "StmtList",
	NT_STMT_LIST_T:    "StmtList'",
	NT_STMT:           "Stmt",
	NT_ASSIGN_TAIL:    "AssignTail",
	NT_LVAL_INDEX_TAIL: "LvalIdxTail",
	NT_EXPR:           "Expr",
	NT_EXPR_T:         "Expr'",
	NT_TERM:           "Term",
	NT_TERM_T:         "Term'",
	NT_FACT:           "Fact",
	NT_FACT_ID_TAIL:   "FactIdTail",
	NT_COND:           "Cond",
	NT_REL_OP:         "RelOp",
	NT_IF_TAIL:        "IfTail",
	NT_ARG_LIST:       "ArgList",
	NT_WRITE_ARG:      "WriteArg",
	NT_WRITE_TAIL:     "WriteTail",
}

func (s Symbol) String() string {
	if s < 100 {
		return lexer.TokenType(s).String()
	}
	if n, ok := symName[s]; ok {
		return n
	}
	if s >= 200 {
		return fmt.Sprintf("SEM(%d)", s-200)
	}
	return fmt.Sprintf("?(%d)", s)
}

// =============================================================================
// SemValue — значение, связанное с семантическим действием
// =============================================================================
// Когда parser вкладывает в магазин SEM_PUSH_NUM, ему нужно сохранить, КАКОЕ
// именно число положить. Для этого параллельно стеку символов ведётся стек
// семантических значений (semStack). Действия снимают значения по необходимости.
type SemValue struct {
	Tok lexer.Token
}

// =============================================================================
// ParseError
// =============================================================================
type ParseError struct {
	Line int
	Col  int
	Msg  string
}

func (e *ParseError) Error() string {
	return fmt.Sprintf("Синтаксическая ошибка [строка %d, символ %d]: %s",
		e.Line, e.Col, e.Msg)
}
