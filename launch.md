# Быстрый старт

## Сборка

```bash
cd translator
go build -o minilang.exe ./cmd/minilang
```

## Запуск всех тестов

```bash
go test ./...
```

## Демонстрация

```bash
# простая формула
echo "1 2 3 4   2 -8 6" | .\minilang.exe examples/01_formulas.ml
# 2.5
# 16

# сортировка пузырьком
echo "8  64 25 12 22 11 90 50 33" | .\minilang.exe examples/02_sort.ml
# 11 12 22 25 33 50 64 90 (по строкам)

# факториал
echo "6" | .\minilang.exe examples/03_factorial.ml
# 720

# НОД (Евклид)
echo "48 36" | .\minilang.exe examples/04_gcd.ml
# 12

# вывод текста (строковые литералы в апострофах)
echo "7" | .\minilang.exe examples/08_text.ml
# Vvedite chislo:
# Vy vveli:
# 7
# Kvadrat:
# 49
# Gotovo!

# ошибки с диагностикой
.\minilang.exe examples/05_error_syntax.ml
# Синтаксическая ошибка [строка 5, символ 10]: неожиданный ; (";") при разборе Term

.\minilang.exe examples/06_error_lexical.ml
# Лексическая ошибка [строка 5, символ 8]: недопустимый символ '@'

.\minilang.exe examples/07_error_runtime.ml
# Ошибка выполнения [строка 5, символ 12]: индекс 10 вне границ массива "a" (размер 5)
```

## Просмотр внутреннего представления

```bash
# список лексем
.\minilang.exe -tokens examples/03_factorial.ml

# сгенерированная ОПС
.\minilang.exe -rpn examples/03_factorial.ml

# всё сразу: лексемы + ОПС + выполнение
echo "5" | .\minilang.exe -all examples/03_factorial.ml
```

## Что где

* **`README.md`** — полное описание проекта и связь с пунктами задания
* **`docs/lexer.md`** — список лексем + таблица переходов автомата
* **`docs/grammar.md`** — КС-грамматика и её преобразование в форму Грейбах
* **`docs/rpn.md`** — операции ОПС, формат, семантические действия
* **`lexer/`** — табличный конечный автомат
* **`parser/`** — табличный магазинный автомат + генератор ОПС
* **`interpreter/`** — интерпретатор ОПС
* **`examples/`** — все 7 демонстрационных программ
