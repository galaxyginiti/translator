package lexer

import "testing"

func TestSimpleExpression(t *testing.T) {
	tokens, err := Tokenize("x := 12 + 3.5 * (y - 1);")
	if err != nil {
		t.Fatalf("неожиданная ошибка: %v", err)
	}
	expected := []TokenType{
		TOK_IDENT, TOK_ASSIGN, TOK_INT, TOK_PLUS, TOK_REAL,
		TOK_MUL, TOK_LPAREN, TOK_IDENT, TOK_MINUS, TOK_INT,
		TOK_RPAREN, TOK_SEMI, TOK_EOF,
	}
	if len(tokens) != len(expected) {
		t.Fatalf("ожидалось %d токенов, получено %d: %v",
			len(expected), len(tokens), tokens)
	}
	for i, want := range expected {
		if tokens[i].Type != want {
			t.Errorf("токен %d: ожидалось %v, получено %v (%q)",
				i, want, tokens[i].Type, tokens[i].Lexeme)
		}
	}
}

func TestKeywords(t *testing.T) {
	src := "if x < 10 then write(x) else read(y) end while do array"
	tokens, err := Tokenize(src)
	if err != nil {
		t.Fatalf("неожиданная ошибка: %v", err)
	}
	expected := []TokenType{
		TOK_IF, TOK_IDENT, TOK_LT, TOK_INT, TOK_THEN,
		TOK_WRITE, TOK_LPAREN, TOK_IDENT, TOK_RPAREN,
		TOK_ELSE, TOK_READ, TOK_LPAREN, TOK_IDENT, TOK_RPAREN,
		TOK_END, TOK_WHILE, TOK_DO, TOK_ARRAY, TOK_EOF,
	}
	for i, want := range expected {
		if tokens[i].Type != want {
			t.Errorf("токен %d: ожидалось %v, получено %v (%q)",
				i, want, tokens[i].Type, tokens[i].Lexeme)
		}
	}
}

func TestComparisons(t *testing.T) {
	src := "a < b > c <= d >= e = f <> g"
	tokens, _ := Tokenize(src)
	expected := []TokenType{
		TOK_IDENT, TOK_LT, TOK_IDENT, TOK_GT, TOK_IDENT,
		TOK_LE, TOK_IDENT, TOK_GE, TOK_IDENT,
		TOK_EQ, TOK_IDENT, TOK_NE, TOK_IDENT, TOK_EOF,
	}
	for i, want := range expected {
		if tokens[i].Type != want {
			t.Errorf("[%d] ожидалось %v, получено %v", i, want, tokens[i].Type)
		}
	}
}

func TestComment(t *testing.T) {
	src := "x := 1; // это комментарий\ny := 2;"
	tokens, _ := Tokenize(src)
	// должны получить: IDENT := INT ; IDENT := INT ; EOF — без всякого мусора
	expected := []TokenType{
		TOK_IDENT, TOK_ASSIGN, TOK_INT, TOK_SEMI,
		TOK_IDENT, TOK_ASSIGN, TOK_INT, TOK_SEMI, TOK_EOF,
	}
	if len(tokens) != len(expected) {
		t.Fatalf("ожидалось %d токенов, получено %d", len(expected), len(tokens))
	}
	for i, want := range expected {
		if tokens[i].Type != want {
			t.Errorf("[%d] ожидалось %v, получено %v", i, want, tokens[i].Type)
		}
	}
}

func TestError(t *testing.T) {
	_, err := Tokenize("x := 1 @ 2;")
	if err == nil {
		t.Fatal("ожидалась ошибка для символа @")
	}
}

func TestRealNumber(t *testing.T) {
	tokens, err := Tokenize("3.14 0.5 100")
	if err != nil {
		t.Fatal(err)
	}
	if tokens[0].Type != TOK_REAL || tokens[0].Value != 3.14 {
		t.Errorf("ожидался REAL 3.14, получено %v %v", tokens[0].Type, tokens[0].Value)
	}
	if tokens[1].Type != TOK_REAL || tokens[1].Value != 0.5 {
		t.Errorf("ожидался REAL 0.5, получено %v %v", tokens[1].Type, tokens[1].Value)
	}
	if tokens[2].Type != TOK_INT || tokens[2].Value != 100 {
		t.Errorf("ожидался INT 100, получено %v %v", tokens[2].Type, tokens[2].Value)
	}
}

func TestLineAndCol(t *testing.T) {
	src := "x := 1;\n  y := 2;"
	tokens, _ := Tokenize(src)
	if tokens[4].Type != TOK_IDENT || tokens[4].Line != 2 || tokens[4].Col != 3 {
		t.Errorf("y: ожидалось (стр 2, кол 3), получено (стр %d, кол %d)",
			tokens[4].Line, tokens[4].Col)
	}
}
