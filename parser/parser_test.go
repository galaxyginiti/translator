package parser

import (
	"strings"
	"testing"

	"translator/lexer"
)

func parse(t *testing.T, src string) []RPNItem {
	t.Helper()
	tokens, err := lexer.Tokenize(src)
	if err != nil {
		t.Fatalf("ошибка лексера: %v", err)
	}
	rpn, err := Parse(tokens)
	if err != nil {
		t.Fatalf("ошибка парсера: %v", err)
	}
	return rpn
}

func opsString(rpn []RPNItem) string {
	parts := make([]string, len(rpn))
	for i, it := range rpn {
		parts[i] = it.String()
	}
	return strings.Join(parts, " ")
}

func TestSimpleAssign(t *testing.T) {
	rpn := parse(t, "x := 1 + 2;")
	got := opsString(rpn)
	// x 1 2 + := HALT
	want := "x 1 2 + := HALT"
	if got != want {
		t.Errorf("ОПС: ожидалось %q, получено %q", want, got)
	}
}

func TestPrecedence(t *testing.T) {
	rpn := parse(t, "x := 1 + 2 * 3;")
	got := opsString(rpn)
	want := "x 1 2 3 * + := HALT"
	if got != want {
		t.Errorf("ОПС: ожидалось %q, получено %q", want, got)
	}
}

func TestParens(t *testing.T) {
	rpn := parse(t, "x := (1 + 2) * 3;")
	got := opsString(rpn)
	want := "x 1 2 + 3 * := HALT"
	if got != want {
		t.Errorf("ОПС: ожидалось %q, получено %q", want, got)
	}
}

func TestIdentInExpr(t *testing.T) {
	rpn := parse(t, "x := y + z;")
	got := opsString(rpn)
	// y и z в выражении — после VAR должен быть RVAL
	want := "x y RVAL z RVAL + := HALT"
	if got != want {
		t.Errorf("ОПС: ожидалось %q, получено %q", want, got)
	}
}

func TestArrayDecl(t *testing.T) {
	rpn := parse(t, "array a[10];")
	got := opsString(rpn)
	want := "a 10 DECL HALT"
	if got != want {
		t.Errorf("ОПС: ожидалось %q, получено %q", want, got)
	}
}

func TestArrayAssign(t *testing.T) {
	rpn := parse(t, "a[i] := 5;")
	got := opsString(rpn)
	// a, i, RVAL (i как rvalue), [], 5, :=
	want := "a i RVAL [] 5 := HALT"
	if got != want {
		t.Errorf("ОПС: ожидалось %q, получено %q", want, got)
	}
}

func TestReadWrite(t *testing.T) {
	rpn := parse(t, "read(x); write(x + 1);")
	got := opsString(rpn)
	// READ-цепочка: x READ
	// WRITE-цепочка: x RVAL 1 + WRITE
	want := "x READ x RVAL 1 + WRITE WRITELN HALT"
	if got != want {
		t.Errorf("ОПС: ожидалось %q, получено %q", want, got)
	}
}

func TestIfThen(t *testing.T) {
	rpn := parse(t, "if x < 10 then write(x) end;")
	// Структура:
	//  x RVAL 10 <         (Cond)
	//  L(end) JZ
	//  x RVAL WRITE
	// (end:)
	got := opsString(rpn)
	if !strings.Contains(got, "RVAL 10 <") {
		t.Errorf("сравнение не найдено: %q", got)
	}
	if !strings.Contains(got, "JZ") {
		t.Errorf("JZ не найден: %q", got)
	}
	if !strings.HasSuffix(got, "WRITE WRITELN HALT") {
		t.Errorf("ожидалось завершение WRITE WRITELN HALT: %q", got)
	}
}

func TestIfElse(t *testing.T) {
	rpn := parse(t, "if x < 10 then write(1) else write(2) end;")
	got := opsString(rpn)
	// Должны быть два JMP-перехода: JZ (после Cond) и JMP (в конце THEN-ветки)
	if strings.Count(got, "JZ") != 1 {
		t.Errorf("должен быть 1 JZ, получено: %q", got)
	}
	if strings.Count(got, "JMP") != 1 {
		t.Errorf("должен быть 1 JMP, получено: %q", got)
	}
}

func TestWhile(t *testing.T) {
	rpn := parse(t, "while i < n do i := i + 1 end;")
	got := opsString(rpn)
	if strings.Count(got, "JZ") != 1 || strings.Count(got, "JMP") != 1 {
		t.Errorf("ожидалось 1 JZ и 1 JMP, получено: %q", got)
	}
}

func TestSyntaxError(t *testing.T) {
	tokens, _ := lexer.Tokenize("x := 1 + ;")
	_, err := Parse(tokens)
	if err == nil {
		t.Fatal("ожидалась синтаксическая ошибка")
	}
	pe, ok := err.(*ParseError)
	if !ok {
		t.Fatalf("ожидался *ParseError, получено %T", err)
	}
	if pe.Line == 0 || pe.Col == 0 {
		t.Errorf("ошибка должна содержать позицию: %v", pe)
	}
}
