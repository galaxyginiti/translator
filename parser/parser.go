package parser

import (
	"fmt"

	"translator/lexer"
)

// =============================================================================
// PARSER — магазинный автомат, генерирующий ОПС
// =============================================================================
//
// Алгоритм работы:
//
//   1. На стек кладётся стартовый символ NT_PROGRAM.
//   2. В цикле:
//        - снимаем верхний символ X
//        - если X — терминал и X совпадает с текущим токеном — потребляем токен
//        - если X — нетерминал — по PARSE_TABLE[X][curTok] получаем правую
//          часть и кладём её в стек в обратном порядке
//        - если X — семантическое действие — выполняем его
//          (генерируем элемент(ы) ОПС)
//   3. Завершаемся, когда X = EOF и текущий токен = EOF.
//
// Параллельно ведётся стек семантических значений semStack — на нём
// сохраняются токены IDENT/INT/REAL/RelOp до момента, когда соответствующее
// действие SEM_PUSH_VAR / SEM_PUSH_NUM / SEM_OP_REL выполнится.
//
// Также есть стек labelStack — для ветвлений: храним адреса меток,
// которые нужно «пропатчить» (back-patching).
//
// =============================================================================

type parser struct {
	tokens   []lexer.Token
	pos      int          // индекс текущего токена
	stack    []Symbol     // магазин синтаксического анализатора
	semStack []SemValue   // стек семантических значений
	labels   []int        // стек индексов меток (для патчинга переходов)
	rpn      []RPNItem    // выходная ОПС
}

// Parse — главная функция. Принимает все токены, возвращает ОПС или ошибку.
func Parse(tokens []lexer.Token) ([]RPNItem, error) {
	p := &parser{tokens: tokens}
	// Старт: на дне магазина EOF, сверху — Program.
	p.push(Symbol(lexer.TOK_EOF))
	p.push(NT_PROGRAM)

	for len(p.stack) > 0 {
		top := p.pop()
		curTok := p.cur()

		if isAction(top) {
			if err := p.execAction(top, curTok); err != nil {
				return nil, err
			}
			continue
		}

		if isTerminal(top) {
			tt := lexer.TokenType(top)
			if tt != curTok.Type {
				return nil, &ParseError{
					Line: curTok.Line, Col: curTok.Col,
					Msg: fmt.Sprintf("ожидался %s, получен %s (%q)",
						tt, curTok.Type, curTok.Lexeme),
				}
			}
			// Сохраним токен на семантический стек (потом возьмёт
			// SEM_PUSH_VAR / SEM_PUSH_NUM / SEM_OP_REL).
			if needsSemValue(tt) {
				p.semStack = append(p.semStack, SemValue{Tok: curTok})
			}
			p.advance()
			continue
		}

		// Нетерминал — берём правило из таблицы.
		key := ptKey{nt: top, tok: curTok.Type}
		r, ok := parseTable[key]
		if !ok {
			return nil, &ParseError{
				Line: curTok.Line, Col: curTok.Col,
				Msg: fmt.Sprintf("неожиданный %s (%q) при разборе %s",
					curTok.Type, curTok.Lexeme, top),
			}
		}
		// Кладём в обратном порядке.
		for i := len(r) - 1; i >= 0; i-- {
			p.push(r[i])
		}
	}

	// должен быть HALT, чтобы интерпретатор остановился
	p.emit(RPNItem{Kind: RPN_OP, Op: OP_HALT})
	return p.rpn, nil
}

// =============================================================================
// Стек символов
// =============================================================================

func (p *parser) push(s Symbol)      { p.stack = append(p.stack, s) }
func (p *parser) pop() Symbol {
	n := len(p.stack)
	x := p.stack[n-1]
	p.stack = p.stack[:n-1]
	return x
}

// =============================================================================
// Поток токенов
// =============================================================================

func (p *parser) cur() lexer.Token {
	if p.pos >= len(p.tokens) {
		return lexer.Token{Type: lexer.TOK_EOF}
	}
	return p.tokens[p.pos]
}
func (p *parser) advance() { p.pos++ }

// =============================================================================
// Классификация символов магазина
// =============================================================================

func isTerminal(s Symbol) bool { return s >= 0 && s < 100 }
func isNonterm(s Symbol) bool  { return s >= 100 && s < 200 }
func isAction(s Symbol) bool   { return s >= 200 }

// нужно ли при чтении этого терминала запоминать токен в семантическом стеке.
func needsSemValue(t lexer.TokenType) bool {
	switch t {
	case lexer.TOK_IDENT, lexer.TOK_INT, lexer.TOK_REAL, lexer.TOK_STRING,
		lexer.TOK_LT, lexer.TOK_GT, lexer.TOK_LE, lexer.TOK_GE,
		lexer.TOK_EQ, lexer.TOK_NE:
		return true
	}
	return false
}

// =============================================================================
// Эмиссия ОПС
// =============================================================================

func (p *parser) emit(it RPNItem) int {
	p.rpn = append(p.rpn, it)
	return len(p.rpn) - 1
}

func (p *parser) popSem() SemValue {
	n := len(p.semStack)
	v := p.semStack[n-1]
	p.semStack = p.semStack[:n-1]
	return v
}

// =============================================================================
// Семантические действия
// =============================================================================

func (p *parser) execAction(act Symbol, curTok lexer.Token) error {
	switch act {

	case SEM_PUSH_NUM:
		v := p.popSem()
		p.emit(num(v.Tok.Value, v.Tok))

	case SEM_PUSH_VAR:
		v := p.popSem()
		p.emit(vr(v.Tok.Lexeme, v.Tok))

	case SEM_OP_ADD:
		p.emit(op(OP_ADD, curTok))
	case SEM_OP_SUB:
		p.emit(op(OP_SUB, curTok))
	case SEM_OP_MUL:
		p.emit(op(OP_MUL, curTok))
	case SEM_OP_DIV:
		p.emit(op(OP_DIV, curTok))
	case SEM_OP_NEG:
		p.emit(op(OP_NEG, curTok))

	case SEM_OP_INDEX:
		p.emit(op(OP_INDEX, curTok))
	case SEM_OP_RVAL:
		p.emit(op(OP_RVAL, curTok))
	case SEM_OP_ASSIGN:
		p.emit(op(OP_ASSIGN, curTok))
	case SEM_OP_READ:
		p.emit(op(OP_READ, curTok))
	case SEM_OP_WRITE:
		p.emit(op(OP_WRITE, curTok))
	case SEM_OP_WRITE_STR:
		// в semStack лежит токен STRING; текст в Lexeme
		v := p.popSem()
		p.emit(RPNItem{
			Kind: RPN_OP, Op: OP_WRITE_STR, Name: v.Tok.Lexeme,
			Line: v.Tok.Line, Col: v.Tok.Col,
		})
	case SEM_OP_WRITELN:
		p.emit(op(OP_WRITELN, curTok))
	case SEM_OP_DECL:
		p.emit(op(OP_DECL, curTok))

	case SEM_OP_REL:
		// в semStack лежит токен оператора сравнения
		v := p.popSem()
		p.emit(op(relOpFor(v.Tok.Type), v.Tok))

	// ---- if ----
	case SEM_IF_AFTER_COND:
		// Cond уже на стеке исполнения; нам нужно: cond L(?) JZ
		// эмитим LBL с Addr=-1 (заплатка) и JZ
		lblIdx := p.emit(lbl(-1))
		p.emit(op(OP_JZ, curTok))
		// запомним lblIdx — потом пропатчим
		p.labels = append(p.labels, lblIdx)

	case SEM_IF_AFTER_THEN:
		// есть ELSE: после THEN-блока выдать L(m2) JMP, потом пропатчить m1.
		// На стеке labels сейчас m1.
		m2 := p.emit(lbl(-1))
		p.emit(op(OP_JMP, curTok))
		// пропатчим m1 на текущую позицию (после JMP)
		m1 := p.popLabel()
		p.rpn[m1].Addr = len(p.rpn)
		// и положим m2 на стек — пропатчим в SEM_IF_END
		p.labels = append(p.labels, m2)

	case SEM_IF_NO_ELSE:
		// нет ELSE: пропатчить m1 на текущую позицию
		m1 := p.popLabel()
		p.rpn[m1].Addr = len(p.rpn)

	case SEM_IF_END:
		// конец IF с ELSE: пропатчить m2
		m2 := p.popLabel()
		p.rpn[m2].Addr = len(p.rpn)

	// ---- while ----
	case SEM_WHILE_BEGIN:
		// запомнить адрес начала цикла (текущая позиция в RPN)
		p.labels = append(p.labels, len(p.rpn))

	case SEM_WHILE_AFTER_COND:
		// после Cond: эмитим L(end) JZ
		end := p.emit(lbl(-1))
		p.emit(op(OP_JZ, curTok))
		// порядок на стеке: ... begin end (вершина — end)
		p.labels = append(p.labels, end)

	case SEM_WHILE_END:
		// извлекаем end и begin
		end := p.popLabel()
		begin := p.popLabel()
		// эмитим L(begin) JMP
		bIdx := p.emit(lbl(begin))
		_ = bIdx
		p.emit(op(OP_JMP, curTok))
		// пропатчим end на текущую позицию
		p.rpn[end].Addr = len(p.rpn)

	default:
		return fmt.Errorf("неизвестное семантическое действие %d", act)
	}
	return nil
}

func (p *parser) popLabel() int {
	n := len(p.labels)
	x := p.labels[n-1]
	p.labels = p.labels[:n-1]
	return x
}

func relOpFor(t lexer.TokenType) OpCode {
	switch t {
	case lexer.TOK_LT:
		return OP_LT
	case lexer.TOK_GT:
		return OP_GT
	case lexer.TOK_LE:
		return OP_LE
	case lexer.TOK_GE:
		return OP_GE
	case lexer.TOK_EQ:
		return OP_EQ
	case lexer.TOK_NE:
		return OP_NE
	}
	return OP_EQ // unreachable
}

// =============================================================================
// Печать ОПС — для отладки и отчёта
// =============================================================================

func FormatRPN(rpn []RPNItem) string {
	out := ""
	for i, it := range rpn {
		out += fmt.Sprintf("%3d: %s\n", i, it.String())
	}
	return out
}
