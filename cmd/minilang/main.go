// minilang — учебный транслятор-интерпретатор языка MiniLang.
//
// Использование:
//   minilang <файл.ml>                   — выполнить программу
//   minilang -tokens <файл.ml>           — показать список лексем
//   minilang -rpn    <файл.ml>           — показать ОПС
//   minilang -all    <файл.ml>           — показать всё и выполнить
//
// Ввод (read) считывается со стандартного входа.
// Вывод (write) пишется в стандартный выход.
// Диагностика ошибок — в стандартный поток ошибок.
package main

import (
	"flag"
	"fmt"
	"io"
	"os"

	"translator/interpreter"
	"translator/lexer"
	"translator/parser"
)

func main() {
	showTokens := flag.Bool("tokens", false, "вывести список лексем и выйти")
	showRPN := flag.Bool("rpn", false, "вывести ОПС и выйти")
	showAll := flag.Bool("all", false, "вывести лексемы, ОПС и затем выполнить")
	flag.Usage = usage
	flag.Parse()

	if flag.NArg() < 1 {
		usage()
		os.Exit(2)
	}
	path := flag.Arg(0)

	data, err := os.ReadFile(path)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Не удалось прочитать %s: %v\n", path, err)
		os.Exit(1)
	}
	src := string(data)

	// 1) ЛЕКСИЧЕСКИЙ АНАЛИЗ
	tokens, err := lexer.Tokenize(src)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	if *showTokens || *showAll {
		printTokens(os.Stdout, tokens)
	}
	if *showTokens {
		return
	}

	// 2) СИНТАКСИЧЕСКИЙ АНАЛИЗ + ГЕНЕРАЦИЯ ОПС
	rpn, err := parser.Parse(tokens)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	if *showRPN || *showAll {
		fmt.Println("=== ОПС ===")
		fmt.Print(parser.FormatRPN(rpn))
	}
	if *showRPN {
		return
	}

	if *showAll {
		fmt.Println("=== ВЫПОЛНЕНИЕ ===")
	}

	// 3) ИНТЕРПРЕТАЦИЯ
	if err := interpreter.Run(rpn, os.Stdin, os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func printTokens(w io.Writer, toks []lexer.Token) {
	fmt.Fprintln(w, "=== ЛЕКСЕМЫ ===")
	fmt.Fprintf(w, "%-4s  %-8s  %-12s  %s\n", "№", "тип", "значение", "позиция")
	for i, t := range toks {
		val := t.Lexeme
		if t.Type == lexer.TOK_INT || t.Type == lexer.TOK_REAL {
			val = fmt.Sprintf("%g", t.Value)
		}
		fmt.Fprintf(w, "%-4d  %-8s  %-12s  стр %d, кол %d\n",
			i, t.Type, val, t.Line, t.Col)
	}
}

func usage() {
	fmt.Fprintln(os.Stderr, `MiniLang — транслятор-интерпретатор.

Использование:
  minilang [флаги] <файл.ml>

Флаги:
  -tokens   только лексический анализ — печать списка лексем
  -rpn      печать сгенерированной ОПС (без выполнения)
  -all      печать лексем + ОПС + выполнение

Примеры:
  minilang program.ml
  echo "10 32" | minilang program.ml
  minilang -all program.ml`)
}
