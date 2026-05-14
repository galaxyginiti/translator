package interpreter

import (
	"bytes"
	"strings"
	"testing"

	"translator/lexer"
	"translator/parser"
)

func run(t *testing.T, src, input string) (string, error) {
	t.Helper()
	tokens, err := lexer.Tokenize(src)
	if err != nil {
		return "", err
	}
	rpn, err := parser.Parse(tokens)
	if err != nil {
		return "", err
	}
	var out bytes.Buffer
	err = Run(rpn, strings.NewReader(input), &out)
	return out.String(), err
}

func TestSimple(t *testing.T) {
	src := `
		x := 2 + 3 * 4;
		write(x);
	`
	out, err := run(t, src, "")
	if err != nil {
		t.Fatal(err)
	}
	if strings.TrimSpace(out) != "14" {
		t.Errorf("ожидалось 14, получено %q", out)
	}
}

func TestPrecedenceAndParens(t *testing.T) {
	src := `
		x := (2 + 3) * 4;
		write(x);
	`
	out, _ := run(t, src, "")
	if strings.TrimSpace(out) != "20" {
		t.Errorf("ожидалось 20, получено %q", out)
	}
}

func TestReadWrite(t *testing.T) {
	src := `
		read(a);
		read(b);
		write(a + b);
	`
	out, err := run(t, src, "10 32")
	if err != nil {
		t.Fatal(err)
	}
	if strings.TrimSpace(out) != "42" {
		t.Errorf("ожидалось 42, получено %q", out)
	}
}

func TestRealNumbers(t *testing.T) {
	src := `
		read(x);
		write(x * 2.5);
	`
	out, err := run(t, src, "4")
	if err != nil {
		t.Fatal(err)
	}
	if strings.TrimSpace(out) != "10" {
		t.Errorf("ожидалось 10, получено %q", out)
	}
}

func TestUnaryMinus(t *testing.T) {
	src := `x := -5; write(x + 10);`
	out, _ := run(t, src, "")
	if strings.TrimSpace(out) != "5" {
		t.Errorf("ожидалось 5, получено %q", out)
	}
}

func TestIfThen(t *testing.T) {
	src := `
		read(x);
		if x > 0 then write(1) end;
		if x <= 0 then write(0) end;
	`
	for _, c := range []struct {
		in, want string
	}{
		{"5", "1"},
		{"-3", "0"},
		{"0", "0"},
	} {
		out, err := run(t, src, c.in)
		if err != nil {
			t.Fatalf("вход %q: %v", c.in, err)
		}
		if strings.TrimSpace(out) != c.want {
			t.Errorf("вход %q: ожидалось %q, получено %q", c.in, c.want, strings.TrimSpace(out))
		}
	}
}

func TestIfElse(t *testing.T) {
	src := `
		read(x);
		if x > 0 then
			write(1)
		else
			write(2)
		end;
	`
	for _, c := range []struct{ in, want string }{
		{"5", "1"}, {"-3", "2"},
	} {
		out, _ := run(t, src, c.in)
		if strings.TrimSpace(out) != c.want {
			t.Errorf("вход %q: ожидалось %q, получено %q", c.in, c.want, strings.TrimSpace(out))
		}
	}
}

func TestWhileSum(t *testing.T) {
	// сумма чисел от 1 до n
	src := `
		read(n);
		i := 1;
		s := 0;
		while i <= n do
			s := s + i;
			i := i + 1
		end;
		write(s);
	`
	out, err := run(t, src, "10")
	if err != nil {
		t.Fatal(err)
	}
	if strings.TrimSpace(out) != "55" {
		t.Errorf("ожидалось 55, получено %q", out)
	}
}

func TestArrayBasic(t *testing.T) {
	src := `
		array a[3];
		a[0] := 10;
		a[1] := 20;
		a[2] := 30;
		write(a[0] + a[1] + a[2]);
	`
	out, _ := run(t, src, "")
	if strings.TrimSpace(out) != "60" {
		t.Errorf("ожидалось 60, получено %q", out)
	}
}

func TestArraySort(t *testing.T) {
	// Тест из задания: ввод n, ввод n элементов, сортировка, вывод
	src := `
		read(n);
		array a[100];
		i := 0;
		while i < n do
			read(a[i]);
			i := i + 1
		end;

		// сортировка пузырьком
		i := 0;
		while i < n - 1 do
			j := 0;
			while j < n - 1 - i do
				if a[j] > a[j + 1] then
					t := a[j];
					a[j] := a[j + 1];
					a[j + 1] := t
				end;
				j := j + 1
			end;
			i := i + 1
		end;

		// вывод
		i := 0;
		while i < n do
			write(a[i]);
			i := i + 1
		end;
	`
	out, err := run(t, src, "5  3 1 4 1 5")
	t.Logf("OUT=%q ERR=%v", out, err)
	if err != nil {
		t.Fatalf("ошибка выполнения: %v", err)
	}
	got := strings.Fields(out)
	want := []string{"1", "1", "3", "4", "5"}
	if len(got) != len(want) {
		t.Fatalf("ожидалось %d значений, получено %d: %q", len(want), len(got), out)
	}
	for i := range got {
		if got[i] != want[i] {
			t.Errorf("элемент %d: ожидалось %s, получено %s", i, want[i], got[i])
		}
	}
}

func TestDivisionByZero(t *testing.T) {
	_, err := run(t, "x := 1 / 0;", "")
	if err == nil {
		t.Fatal("ожидалось деление на ноль")
	}
}

func TestIndexOutOfBounds(t *testing.T) {
	_, err := run(t, "array a[3]; write(a[5]);", "")
	if err == nil {
		t.Fatal("ожидалась ошибка выхода за границы")
	}
}

func TestUninitializedVar(t *testing.T) {
	_, err := run(t, "write(z);", "")
	if err == nil {
		t.Fatal("ожидалась ошибка неинициализированной переменной")
	}
}
