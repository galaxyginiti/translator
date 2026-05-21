package interpreter

import (
	"bufio"
	"fmt"
	"io"
	"strconv"
	"strings"

	"translator/parser"
)

// =============================================================================
// ИНТЕРПРЕТАТОР ОПС
// =============================================================================
//
// Интерпретатор последовательно проходит по массиву RPNItem и поддерживает
// стек значений. Каждый элемент кладётся / снимается в соответствии со своей
// семантикой (см. parser/rpn.go — список операций).
//
// Значения на стеке могут быть:
//   - числом (float64)
//   - lvalue (ссылкой на переменную или элемент массива) — для := и READ
//
// Тип `value` инкапсулирует и то, и другое.
//
// =============================================================================

// Тип значения на стеке исполнения.
type valueKind int

const (
	vNum   valueKind = iota // обычное число
	vLVal                   // ссылка на переменную (для присваивания)
	vLAddr                  // ссылка на элемент массива arr[i]
)

type value struct {
	kind   valueKind
	num    float64
	name   string // для vLVal и vLAddr — имя переменной / массива
	idx    int    // для vLAddr — индекс
}

// Среда исполнения: переменные и массивы.
type env struct {
	vars   map[string]float64
	arrays map[string][]float64
}

func newEnv() *env {
	return &env{
		vars:   map[string]float64{},
		arrays: map[string][]float64{},
	}
}

// =============================================================================
// RuntimeError
// =============================================================================
type RuntimeError struct {
	Line int
	Col  int
	Msg  string
}

func (e *RuntimeError) Error() string {
	if e.Line > 0 {
		return fmt.Sprintf("Ошибка выполнения [строка %d, символ %d]: %s",
			e.Line, e.Col, e.Msg)
	}
	return "Ошибка выполнения: " + e.Msg
}

func runErr(it parser.RPNItem, msg string) *RuntimeError {
	return &RuntimeError{Line: it.Line, Col: it.Col, Msg: msg}
}

// =============================================================================
// Run — главный цикл интерпретатора
// =============================================================================
//
// rpn   — выходной код (ОПС) парсера
// in    — поток ввода для read()
// out   — поток вывода для write()
//
func Run(rpn []parser.RPNItem, in io.Reader, out io.Writer) error {
	e := newEnv()
	stack := make([]value, 0, 64)
	reader := bufio.NewReader(in)

	push := func(v value) { stack = append(stack, v) }
	pop := func() value {
		n := len(stack)
		v := stack[n-1]
		stack = stack[:n-1]
		return v
	}

	// Получить число из value (если lvalue — разыменовать).
	resolveNum := func(v value, ctxIt parser.RPNItem) (float64, error) {
		switch v.kind {
		case vNum:
			return v.num, nil
		case vLVal:
			x, ok := e.vars[v.name]
			if !ok {
				return 0, runErr(ctxIt,
					fmt.Sprintf("переменная %q не инициализирована", v.name))
			}
			return x, nil
		case vLAddr:
			arr, ok := e.arrays[v.name]
			if !ok {
				return 0, runErr(ctxIt,
					fmt.Sprintf("массив %q не объявлен", v.name))
			}
			if v.idx < 0 || v.idx >= len(arr) {
				return 0, runErr(ctxIt,
					fmt.Sprintf("индекс %d вне границ массива %q (размер %d)",
						v.idx, v.name, len(arr)))
			}
			return arr[v.idx], nil
		}
		return 0, runErr(ctxIt, "внутренняя ошибка: неизвестный вид значения")
	}

	// Записать число по lvalue.
	storeNum := func(target value, x float64, ctxIt parser.RPNItem) error {
		switch target.kind {
		case vLVal:
			e.vars[target.name] = x
		case vLAddr:
			arr, ok := e.arrays[target.name]
			if !ok {
				return runErr(ctxIt,
					fmt.Sprintf("массив %q не объявлен", target.name))
			}
			if target.idx < 0 || target.idx >= len(arr) {
				return runErr(ctxIt,
					fmt.Sprintf("индекс %d вне границ массива %q (размер %d)",
						target.idx, target.name, len(arr)))
			}
			arr[target.idx] = x
		default:
			return runErr(ctxIt, "присваивание не в lvalue")
		}
		return nil
	}

	ip := 0
	for ip < len(rpn) {
		it := rpn[ip]

		switch it.Kind {

		case parser.RPN_NUM:
			push(value{kind: vNum, num: it.Num})
			ip++

		case parser.RPN_VAR:
			// Кладём lvalue.
			push(value{kind: vLVal, name: it.Name})
			ip++

		case parser.RPN_LBL:
			// Просто кладём адрес на стек как число (только для JMP/JZ).
			push(value{kind: vNum, num: float64(it.Addr)})
			ip++

		case parser.RPN_OP:
			switch it.Op {

			case parser.OP_HALT:
				return nil

			// ---- арифметика ----
			case parser.OP_ADD, parser.OP_SUB, parser.OP_MUL, parser.OP_DIV:
				bv := pop()
				av := pop()
				a, err := resolveNum(av, it)
				if err != nil {
					return err
				}
				b, err := resolveNum(bv, it)
				if err != nil {
					return err
				}
				var r float64
				switch it.Op {
				case parser.OP_ADD:
					r = a + b
				case parser.OP_SUB:
					r = a - b
				case parser.OP_MUL:
					r = a * b
				case parser.OP_DIV:
					if b == 0 {
						return runErr(it, "деление на ноль")
					}
					r = a / b
				}
				push(value{kind: vNum, num: r})
				ip++

			case parser.OP_NEG:
				av := pop()
				a, err := resolveNum(av, it)
				if err != nil {
					return err
				}
				push(value{kind: vNum, num: -a})
				ip++

			// ---- сравнения ----
			case parser.OP_LT, parser.OP_GT, parser.OP_LE,
				parser.OP_GE, parser.OP_EQ, parser.OP_NE:
				bv := pop()
				av := pop()
				a, err := resolveNum(av, it)
				if err != nil {
					return err
				}
				b, err := resolveNum(bv, it)
				if err != nil {
					return err
				}
				var ok bool
				switch it.Op {
				case parser.OP_LT: // LT = Less Than: a < b
					ok = a < b
				case parser.OP_GT: // GT = Greater Than: a > b
					ok = a > b
				case parser.OP_LE: // LE = Less or Equal: a <= b
					ok = a <= b
				case parser.OP_GE: // GE = Greater or Equal: a >= b
					ok = a >= b
				case parser.OP_EQ: // EQ = Equal: a = b
					ok = a == b
				case parser.OP_NE: // NE = Not Equal: a <> b
					ok = a != b
				}
				r := 0.0
				if ok {
					r = 1
				}
				push(value{kind: vNum, num: r})
				ip++

			// ---- доступ по индексу ----
			case parser.OP_INDEX:
				// стек: ... base idx -> остаётся lvalue
				idxV := pop()
				baseV := pop()
				if baseV.kind != vLVal {
					return runErr(it, "индексация не по имени массива")
				}
				idxF, err := resolveNum(idxV, it)
				if err != nil {
					return err
				}
				push(value{kind: vLAddr, name: baseV.name, idx: int(idxF)})
				ip++

			// ---- разыменование (lvalue -> rvalue) ----
			case parser.OP_RVAL:
				v := pop()
				x, err := resolveNum(v, it)
				if err != nil {
					return err
				}
				push(value{kind: vNum, num: x})
				ip++

			// ---- присваивание ----
			case parser.OP_ASSIGN:
				// стек: ... target rhs
				rhsV := pop()
				targetV := pop()
				rhs, err := resolveNum(rhsV, it)
				if err != nil {
					return err
				}
				if err := storeNum(targetV, rhs, it); err != nil {
					return err
				}
				ip++

			// ---- объявление массива ----
			case parser.OP_DECL:
				// стек: ... name size
				sizeV := pop()
				nameV := pop()
				if nameV.kind != vLVal {
					return runErr(it, "DECL: ожидалось имя массива")
				}
				sz, err := resolveNum(sizeV, it)
				if err != nil {
					return err
				}
				if sz <= 0 {
					return runErr(it,
						fmt.Sprintf("неположительный размер массива %q: %g",
							nameV.name, sz))
				}
				e.arrays[nameV.name] = make([]float64, int(sz))
				ip++

			// ---- ввод ----
			case parser.OP_READ:
				targetV := pop()
				x, err := readNumber(reader)
				if err != nil {
					return runErr(it, "ошибка ввода: "+err.Error())
				}
				if err := storeNum(targetV, x, it); err != nil {
					return err
				}
				ip++

			// ---- вывод ----
			case parser.OP_WRITE:
				v := pop()
				x, err := resolveNum(v, it)
				if err != nil {
					return err
				}
				fmt.Fprint(out, formatNumber(x))
				ip++

			// ---- вывод строкового литерала ----
			case parser.OP_WRITE_STR:
				fmt.Fprint(out, it.Name)
				ip++

			// ---- перевод строки в конце write(…) ----
			case parser.OP_WRITELN:
				fmt.Fprintln(out)
				ip++

			// ---- переходы ----
			case parser.OP_JMP:
				addrV := pop()
				ip = int(addrV.num)

			case parser.OP_JZ:
				addrV := pop()
				condV := pop()
				cond, err := resolveNum(condV, it)
				if err != nil {
					return err
				}
				if cond == 0 {
					ip = int(addrV.num)
				} else {
					ip++
				}

			default:
				return runErr(it, fmt.Sprintf("неизвестная операция %s", it.Op))
			}
		}
	}
	return nil
}

// readNumber — читает одно число из потока ввода (целое или вещественное).
// Числа могут быть разделены пробелами или переводами строк.
func readNumber(r *bufio.Reader) (float64, error) {
	// Пропускаем пробельные символы.
	var b []byte
	for {
		c, err := r.ReadByte()
		if err != nil {
			if len(b) == 0 {
				return 0, err
			}
			break
		}
		if c == ' ' || c == '\t' || c == '\n' || c == '\r' {
			if len(b) > 0 {
				break
			}
			continue
		}
		b = append(b, c)
	}
	s := strings.TrimSpace(string(b))
	if s == "" {
		return 0, fmt.Errorf("ожидалось число")
	}
	v, err := strconv.ParseFloat(s, 64)
	if err != nil {
		return 0, fmt.Errorf("не число: %q", s)
	}
	return v, nil
}

// formatNumber — печатает целое как "%d", дробное как "%g".
func formatNumber(x float64) string {
	if x == float64(int64(x)) && x > -1e18 && x < 1e18 {
		return strconv.FormatInt(int64(x), 10)
	}
	return strconv.FormatFloat(x, 'g', -1, 64)
}
