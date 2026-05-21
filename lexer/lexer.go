package lexer

import (
	"fmt"
	"strconv"
	"unicode"
)

// =============================================================================
// ЛЕКСИЧЕСКИЙ АНАЛИЗАТОР — ТАБЛИЧНЫЙ КОНЕЧНЫЙ АВТОМАТ
// =============================================================================
//
// Реализован в виде таблично-управляемого детерминированного конечного автомата.
// Таблица переходов:  transitionTable[state][charClass] = (nextState, action)
//
// Каждый входной символ сначала классифицируется (классы символов — столбцы
// таблицы), затем по текущему состоянию (строка таблицы) выбирается
// следующее состояние и действие.
//
// Действия:
//   actAccum  — добавить символ в буфер лексемы и продолжить
//   actEmit   — выдать токен указанного типа; символ НЕ потребляется
//               (откат позиции на 1) — нужно, чтобы разделитель попал
//               в следующую лексему
//   actEmitC  — выдать токен и потребить текущий символ (для односимвольных
//               и завершающих токенов, например `:=` целиком)
//   actSkip   — отбросить символ (пробелы, комментарии)
//   actError  — лексическая ошибка
//
// =============================================================================

// Состояния автомата.
type state int

const (
	sStart    state = iota // начальное
	sIdent                 // идентификатор / ключевое слово
	sInt                   // целое число
	sReal                  // вещественное (после точки)
	sDot                   // встретили точку после числа, ожидаем цифру
	sColon                 // встретили ':', ждём '='
	sLT                    // встретили '<', ждём '=' или '>' или другое
	sGT                    // встретили '>', ждём '='
	sSlash                 // встретили '/', может быть комментарий
	sComment               // внутри комментария //...
	sString                // внутри строкового литерала '...'
	sEnd                   // финальное (ошибочное состояние)
)

// Классы символов — столбцы таблицы.
type charClass int

const (
	cLetter charClass = iota // a-z A-Z _
	cDigit                   // 0-9
	cDot                     // .
	cColon                   // :
	cEq                      // =
	cLT                      // <
	cGT                      // >
	cPlus                    // +
	cMinus                   // -
	cStar                    // *
	cSlash                   // /
	cLParen                  // (
	cRParen                  // )
	cLBrack                  // [
	cRBrack                  // ]
	cSemi                    // ;
	cComma                   // ,
	cSpace                   // пробел, \t
	cNewline                 // \n, \r
	cQuote                   // '   (строковые литералы)
	cEOF                     // конец входа
	cOther                   // всё прочее → ошибка
	cClassCount
)

// Действие.
type action int

const (
	actAccum  action = iota // добавить символ в буфер, перейти в nextState
	actEmit                 // выдать токен emitTok, символ НЕ потребить (откат)
	actEmitC  // выдать токен emitTok и потребить символ (для финализирующих)
	actSkip                 // пропустить символ
	actError                // лексическая ошибка
)

// Ячейка таблицы переходов.
type cell struct {
	next    state
	act     action
	emitTok TokenType // что выдать для actEmit / actEmitC
}

// Удобные конструкторы ячеек.
func goAccum(s state) cell             { return cell{s, actAccum, 0} }
func emit(t TokenType) cell            { return cell{sStart, actEmit, t} }
func emitC(t TokenType) cell           { return cell{sStart, actEmitC, t} }
func skip(s state) cell                { return cell{s, actSkip, 0} }
func errCell() cell                    { return cell{sStart, actError, 0} }

// =============================================================================
// ТАБЛИЦА ПЕРЕХОДОВ
// =============================================================================
//
// Строки — состояния, столбцы — классы символов.
// Описание формируется один раз при инициализации пакета.
//
var transitionTable [sEnd][cClassCount]cell

func init() {
	// По умолчанию любая ячейка — ошибка. Заполним нужные.
	for s := state(0); s < sEnd; s++ {
		for c := charClass(0); c < cClassCount; c++ {
			transitionTable[s][c] = errCell()
		}
	}

	// ---- sStart ----
	t := &transitionTable[sStart]
	t[cLetter]  = goAccum(sIdent)
	t[cDigit]   = goAccum(sInt)
	t[cDot]     = errCell() // число должно начинаться с цифры
	t[cColon]   = goAccum(sColon)
	t[cEq]      = emitC(TOK_EQ)
	t[cLT]      = goAccum(sLT)
	t[cGT]      = goAccum(sGT)
	t[cPlus]    = emitC(TOK_PLUS)
	t[cMinus]   = emitC(TOK_MINUS)
	t[cStar]    = emitC(TOK_MUL)
	t[cSlash]   = goAccum(sSlash)
	t[cLParen]  = emitC(TOK_LPAREN)
	t[cRParen]  = emitC(TOK_RPAREN)
	t[cLBrack]  = emitC(TOK_LBRACK)
	t[cRBrack]  = emitC(TOK_RBRACK)
	t[cSemi]    = emitC(TOK_SEMI)
	t[cComma]   = emitC(TOK_COMMA)
	t[cSpace]   = skip(sStart)
	t[cNewline] = skip(sStart)
	t[cQuote]   = skip(sString) // '...' — начало строки; саму кавычку не кладём в буфер
	t[cEOF]     = emitC(TOK_EOF)

	// ---- sIdent: буква/цифра — продолжаем; иначе — IDENT (или keyword) ----
	t = &transitionTable[sIdent]
	t[cLetter]  = goAccum(sIdent)
	t[cDigit]   = goAccum(sIdent)
	// все прочие символы — выдать IDENT с откатом, lexer сам проверит keyword
	for _, c := range []charClass{
		cDot, cColon, cEq, cLT, cGT, cPlus, cMinus, cStar, cSlash,
		cLParen, cRParen, cLBrack, cRBrack, cSemi, cComma,
		cSpace, cNewline, cEOF, cOther,
	} {
		t[c] = emit(TOK_IDENT)
	}

	// ---- sInt: цифра — продолжаем, точка — переходим к Real, иначе — INT ----
	t = &transitionTable[sInt]
	t[cDigit] = goAccum(sInt)
	t[cDot]   = goAccum(sDot)
	for _, c := range []charClass{
		cLetter, cColon, cEq, cLT, cGT, cPlus, cMinus, cStar, cSlash,
		cLParen, cRParen, cLBrack, cRBrack, cSemi, cComma,
		cSpace, cNewline, cEOF, cOther,
	} {
		t[c] = emit(TOK_INT)
	}

	// ---- sDot: после точки ОБЯЗАТЕЛЬНА цифра ----
	t = &transitionTable[sDot]
	t[cDigit] = goAccum(sReal)
	// иначе ошибка ("12." без дробной части)
	for c := charClass(0); c < cClassCount; c++ {
		if c != cDigit {
			t[c] = errCell()
		}
	}

	// ---- sReal: цифры продолжаются, прочее — выдать REAL ----
	t = &transitionTable[sReal]
	t[cDigit] = goAccum(sReal)
	for _, c := range []charClass{
		cLetter, cDot, cColon, cEq, cLT, cGT, cPlus, cMinus, cStar, cSlash,
		cLParen, cRParen, cLBrack, cRBrack, cSemi, cComma,
		cSpace, cNewline, cEOF, cOther,
	} {
		t[c] = emit(TOK_REAL)
	}

	// ---- sColon: после ':' должно идти '=' ----
	t = &transitionTable[sColon]
	t[cEq] = emitC(TOK_ASSIGN) // ':=' — потребляем '='

	// ---- sLT: после '<' может быть '=' (≤), '>' (≠), иначе — < ----
	t = &transitionTable[sLT]
	t[cEq] = emitC(TOK_LE) // <=
	t[cGT] = emitC(TOK_NE) // <>
	for _, c := range []charClass{
		cLetter, cDigit, cDot, cColon, cLT, cPlus, cMinus, cStar, cSlash,
		cLParen, cRParen, cLBrack, cRBrack, cSemi, cComma,
		cSpace, cNewline, cEOF, cOther,
	} {
		t[c] = emit(TOK_LT)
	}

	// ---- sGT: после '>' может быть '=' (≥), иначе — > ----
	t = &transitionTable[sGT]
	t[cEq] = emitC(TOK_GE)
	for _, c := range []charClass{
		cLetter, cDigit, cDot, cColon, cLT, cGT, cPlus, cMinus, cStar, cSlash,
		cLParen, cRParen, cLBrack, cRBrack, cSemi, cComma,
		cSpace, cNewline, cEOF, cOther,
	} {
		t[c] = emit(TOK_DIV) // не используется, перепишем ниже
	}
	// корректное действие — выдать TOK_GT
	for _, c := range []charClass{
		cLetter, cDigit, cDot, cColon, cLT, cGT, cPlus, cMinus, cStar, cSlash,
		cLParen, cRParen, cLBrack, cRBrack, cSemi, cComma,
		cSpace, cNewline, cEOF, cOther,
	} {
		t[c] = emit(TOK_GT)
	}

	// ---- sSlash: после '/' может быть второй '/' — комментарий ----
	t = &transitionTable[sSlash]
	t[cSlash] = skip(sComment) // отбрасываем уже накопленный '/' и переходим
	for _, c := range []charClass{
		cLetter, cDigit, cDot, cColon, cEq, cLT, cGT, cPlus, cMinus, cStar,
		cLParen, cRParen, cLBrack, cRBrack, cSemi, cComma,
		cSpace, cNewline, cEOF, cOther,
	} {
		t[c] = emit(TOK_DIV)
	}

	// ---- sComment: всё съедаем до перевода строки ----
	t = &transitionTable[sComment]
	for c := charClass(0); c < cClassCount; c++ {
		t[c] = skip(sComment)
	}
	t[cNewline] = skip(sStart)
	t[cEOF]     = emitC(TOK_EOF)

	// ---- sString: внутри '...' — накапливаем любые символы до ' ----
	t = &transitionTable[sString]
	for c := charClass(0); c < cClassCount; c++ {
		t[c] = goAccum(sString)
	}
	t[cQuote]   = emitC(TOK_STRING) // завершающая кавычка
	t[cNewline] = errCell()         // перевод строки внутри строки запрещён
	t[cEOF]     = errCell()         // незакрытая строка
}

// classify — классификатор символа (превращает символ в столбец таблицы).
func classify(r rune) charClass {
	switch {
	case r == 0:
		return cEOF
	case r == ' ' || r == '\t':
		return cSpace
	case r == '\n' || r == '\r':
		return cNewline
	case r == '_' || unicode.IsLetter(r):
		return cLetter
	case unicode.IsDigit(r):
		return cDigit
	}
	switch r {
	case '.':
		return cDot
	case ':':
		return cColon
	case '=':
		return cEq
	case '<':
		return cLT
	case '>':
		return cGT
	case '+':
		return cPlus
	case '-':
		return cMinus
	case '*':
		return cStar
	case '/':
		return cSlash
	case '(':
		return cLParen
	case ')':
		return cRParen
	case '[':
		return cLBrack
	case ']':
		return cRBrack
	case ';':
		return cSemi
	case ',':
		return cComma
	case '\'':
		return cQuote
	}
	return cOther
}

// =============================================================================
// LexError — ошибка с указанием строки и колонки.
// =============================================================================
type LexError struct {
	Line int
	Col  int
	Msg  string
}

func (e *LexError) Error() string {
	return fmt.Sprintf("Лексическая ошибка [строка %d, символ %d]: %s",
		e.Line, e.Col, e.Msg)
}

// =============================================================================
// Lexer — состояние лексического анализатора.
// =============================================================================
type Lexer struct {
	src  []rune // исходный текст
	pos  int    // текущая позиция (индекс в src)
	line int    // текущая строка (1-based)
	col  int    // текущий столбец (1-based)
}

func New(source string) *Lexer {
	return &Lexer{src: []rune(source), pos: 0, line: 1, col: 1}
}

// peek — текущий символ или 0 (EOF).
func (l *Lexer) peek() rune {
	if l.pos >= len(l.src) {
		return 0
	}
	return l.src[l.pos]
}

// advance — потребить текущий символ, обновив (line,col).
func (l *Lexer) advance() {
	if l.pos >= len(l.src) {
		return
	}
	if l.src[l.pos] == '\n' {
		l.line++
		l.col = 1
	} else {
		l.col++
	}
	l.pos++
}

// NextToken — получить следующий токен, прогоняя автомат по таблице.
func (l *Lexer) NextToken() (Token, error) {
	cur := sStart
	var buf []rune
	startLine, startCol := l.line, l.col

	for {
		ch := l.peek()
		cls := classify(ch)
		c := transitionTable[cur][cls]

		switch c.act {

		case actAccum:
			if cur == sStart {
				startLine, startCol = l.line, l.col
			}
			buf = append(buf, ch)
			l.advance()
			cur = c.next

		case actSkip:
			l.advance()
			// при возврате (или нахождении) в sStart лексема ещё не начата —
			// сбрасываем буфер и обновляем стартовую позицию
			if c.next == sStart {
				buf = buf[:0]
				startLine, startCol = l.line, l.col
			}
			cur = c.next

		case actEmit:
			// откат: символ не потребляем, токен сформирован из buf
			return makeToken(c.emitTok, buf, startLine, startCol)

		case actEmitC:
			// для одиночных и финализирующих лексем (':=' и т.п.):
			// если буфер пуст — стартом был текущий символ
			if len(buf) == 0 {
				startLine, startCol = l.line, l.col
			}
			buf = append(buf, ch)
			l.advance()
			return makeToken(c.emitTok, buf, startLine, startCol)

		case actError:
			msg := fmt.Sprintf("недопустимый символ %q", ch)
			if ch == 0 {
				msg = "неожиданный конец входа"
			}
			// продвинемся, чтобы не зациклиться
			if ch != 0 {
				l.advance()
			}
			return Token{Type: TOK_ERROR, Line: startLine, Col: startCol},
				&LexError{Line: startLine, Col: startCol, Msg: msg}
		}
	}
}

// makeToken — постобработка: ключевые слова, числовые значения.
func makeToken(t TokenType, buf []rune, line, col int) (Token, error) {
	lex := string(buf)
	tok := Token{Type: t, Lexeme: lex, Line: line, Col: col}

	if t == TOK_IDENT {
		// проверка ключевого слова
		if kw, ok := keywords[lex]; ok {
			tok.Type = kw
		}
	}
	if t == TOK_INT {
		v, err := strconv.ParseInt(lex, 10, 64)
		if err != nil {
			return tok, &LexError{Line: line, Col: col,
				Msg: "ошибка разбора целого числа: " + err.Error()}
		}
		tok.Value = float64(v)
	}
	if t == TOK_REAL {
		v, err := strconv.ParseFloat(lex, 64)
		if err != nil {
			return tok, &LexError{Line: line, Col: col,
				Msg: "ошибка разбора вещественного числа: " + err.Error()}
		}
		tok.Value = v
	}
	if t == TOK_STRING {
		// из буфера убираем закрывающую кавычку (открывающая была вырезана actSkip)
		if len(lex) > 0 && lex[len(lex)-1] == '\'' {
			tok.Lexeme = lex[:len(lex)-1]
		}
	}
	return tok, nil
}

// Tokenize — собрать все токены до EOF. Удобно для тестов и отладки.
func Tokenize(source string) ([]Token, error) {
	l := New(source)
	var out []Token
	for {
		tk, err := l.NextToken()
		if err != nil {
			return out, err
		}
		out = append(out, tk)
		if tk.Type == TOK_EOF {
			return out, nil
		}
	}
}
