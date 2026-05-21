package parser

import (
	"fmt"

	"translator/lexer"
)

// =============================================================================
// ФОРМАТ ОПС (Обратной Польской Записи)
// =============================================================================
//
// ОПС — это последовательность элементов (RPNItem). Каждый элемент имеет тип:
//
//   RPN_NUM   — числовая константа (поле Num)
//   RPN_VAR   — имя переменной    (поле Name); при выполнении кладёт на стек
//                                  ССЫЛКУ (lvalue) на переменную
//   RPN_OP    — операция          (поле Op)  — см. список операций ниже
//   RPN_LBL   — метка (адрес перехода); поле Addr — индекс в массиве элементов
//
// Метки используются операциями переходов JMP / JZ.
//
// =============================================================================
// СПИСОК ОПЕРАЦИЙ ОПС
// =============================================================================

type OpCode int

const (
	OP_ADD     OpCode = iota // +    : a b ADD       -> a+b
	OP_SUB                   // -    : a b SUB       -> a-b
	OP_MUL                   // *    : a b MUL       -> a*b
	OP_DIV                   // /    : a b DIV       -> a/b
	OP_NEG                   // унарный минус: a NEG -> -a

	OP_LT // <   : a b LT  -> 1 если a<b, иначе 0
	OP_GT // >
	OP_LE // <=
	OP_GE // >=
	OP_EQ // =
	OP_NE // <>

	OP_ASSIGN // :=   : addr value ASSIGN  — присваивание (стек: лев., прав.)
	OP_INDEX  // []   : addr i INDEX       -> ссылка на arr[i]
	OP_DECL   // массив: name size DECL    — выделить массив name размера size

	OP_READ  // READ : addr READ           — прочитать число из stdin в addr
	OP_WRITE // WRITE: value WRITE         — вывести значение
	OP_WRITE_STR // WRITE_STR — вывести строковый литерал (текст в поле Name)
	OP_WRITELN   // WRITELN   — вывести перевод строки (в конце write(…))

	OP_JMP // безусловный переход; берёт метку с вершины стека
	OP_JZ  // условный: cond addr JZ — если cond==0, перейти на addr

	OP_RVAL // снять lvalue, положить rvalue (нужно после доступа по индексу
	//         в правой части выражения)

	OP_HALT // конец программы
)

var opNames = map[OpCode]string{
	OP_ADD: "+", OP_SUB: "-", OP_MUL: "*", OP_DIV: "/", OP_NEG: "@-",
	OP_LT: "<", OP_GT: ">", OP_LE: "<=", OP_GE: ">=", OP_EQ: "=", OP_NE: "<>",
	OP_ASSIGN: ":=", OP_INDEX: "[]", OP_DECL: "DECL",
	OP_READ: "READ", OP_WRITE: "WRITE", OP_WRITE_STR: "WRITE_STR", OP_WRITELN: "WRITELN",
	OP_JMP: "JMP", OP_JZ: "JZ",
	OP_RVAL: "RVAL", OP_HALT: "HALT",
}

func (o OpCode) String() string {
	if s, ok := opNames[o]; ok {
		return s
	}
	return "?"
}

// =============================================================================
// Элемент ОПС
// =============================================================================

type RPNKind int

const (
	RPN_NUM RPNKind = iota
	RPN_VAR
	RPN_OP
	RPN_LBL // ссылка на адрес (индекс в RPN); кладётся на стек интерпретатором
)

type RPNItem struct {
	Kind RPNKind
	Num  float64 // для RPN_NUM
	Name string  // для RPN_VAR
	Op   OpCode  // для RPN_OP
	Addr int     // для RPN_LBL: индекс перехода. -1 = ещё не разрешено

	// для диагностики
	Line int
	Col  int
}

func (r RPNItem) String() string {
	switch r.Kind {
	case RPN_NUM:
		return fmt.Sprintf("%g", r.Num)
	case RPN_VAR:
		return r.Name
	case RPN_OP:
		return r.Op.String()
	case RPN_LBL:
		return fmt.Sprintf("L(%d)", r.Addr)
	}
	return "?"
}

// =============================================================================
// Удобные конструкторы элементов ОПС
// =============================================================================

func num(v float64, t lexer.Token) RPNItem {
	return RPNItem{Kind: RPN_NUM, Num: v, Line: t.Line, Col: t.Col}
}
func vr(name string, t lexer.Token) RPNItem {
	return RPNItem{Kind: RPN_VAR, Name: name, Line: t.Line, Col: t.Col}
}
func op(c OpCode, t lexer.Token) RPNItem {
	return RPNItem{Kind: RPN_OP, Op: c, Line: t.Line, Col: t.Col}
}
func lbl(addr int) RPNItem {
	return RPNItem{Kind: RPN_LBL, Addr: addr}
}
