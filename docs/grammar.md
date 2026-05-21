# КС-грамматика языка MiniLang

## 1. Исходная КС-грамматика

В качестве терминалов используются лексемы (см. `docs/lexer.md`).
Стартовый символ — `Program`. Запись `ε` означает пустую цепочку.

```
(1)  Program       → StmtList

(2)  StmtList      → Stmt
                   | Stmt ; StmtList

(3)  Stmt          → IDENT := Expr
                   | IDENT [ Expr ] := Expr
                   | ARRAY IDENT [ Expr ]
                   | READ ( Lvalue )
                   | WRITE ( WriteArg )
                   | IF Cond THEN StmtList END
                   | IF Cond THEN StmtList ELSE StmtList END
                   | WHILE Cond DO StmtList END

(4)  Lvalue        → IDENT
                   | IDENT [ Expr ]

(4a) WriteArg      → Expr
                   | STRING            (строковый литерал '...')

(4b) WriteList     → WriteArg ( , WriteArg )*    (список аргументов write)

(5)  Cond          → Expr RelOp Expr

(6)  RelOp         → < | > | <= | >= | = | <>

(7)  Expr          → Expr + Term
                   | Expr - Term
                   | Term

(8)  Term          → Term * Fact
                   | Term / Fact
                   | Fact

(9)  Fact          → ( Expr )
                   | INT
                   | REAL
                   | IDENT
                   | IDENT [ Expr ]
                   | - Fact
```

### Свойства грамматики

* Двухприоритетные арифметические выражения: `+`, `-` — низший
  приоритет (правило 7), `*`, `/` — высший (правило 8). Скобки
  переопределяют приоритет (правило 9). Левая ассоциативность.
* Условные операторы и циклы используют общую конструкцию `Cond`
  (правило 5), которая обязательно содержит ровно один оператор
  сравнения. Это упрощает разбор и соответствует учебной модели.
* `if/else` и `if` без `else` различаются синтаксически (две правые
  части в правиле 3).
* `;` в правиле 2 — **разделитель** между инструкциями. В реализации
  допускается необязательный завершающий `;` перед `END`/`ELSE`/`EOF`
  (это удобство, реализованное в правилах хвоста списка).

## 2. Преобразование в нестрогую нормальную форму Грейбах

### 2.1 Что такое НФГ

В **нормальной форме Грейбах** правая часть каждого правила имеет вид
`a A₁ A₂ ... Aₙ`, где `a` — терминал, а `A_i` — нетерминалы.
В **нестрогой нормальной форме Грейбах** дополнительно разрешается
правило `A → ε`. Такая форма удобна для **LL(1)-разбора магазинным
автоматом**: выбор правила однозначно определяется парой (нетерминал,
текущий терминал) — если у каждого правила правая часть начинается
с конкретного терминала, конфликтов нет.

### 2.2 Шаги преобразования

Над исходной грамматикой выполняются:

1. **Устранение левой рекурсии** в правилах `Expr` и `Term`.
2. **Левая факторизация** правил с общими префиксами (`Stmt` для
   идентификатора в начале, `IF` с `else`/без `else`).
3. **Поднятие терминала в начало каждой правой части** — оставшиеся
   нетерминальные начала переписываются через создание новых
   нетерминалов-«хвостов».

### 2.3 Грамматика после преобразования

Ниже приведена итоговая грамматика, реализованная в `parser/table.go`.
Имена в фигурных скобках — это **семантические действия** для генерации
ОПС (см. `docs/rpn.md` §3); в синтаксической грамматике они формально
рассматриваются как ε-правила.

```
( 1) Program     → StmtList EOF

( 2) StmtList    → Stmt StmtList'
( 3) StmtList'   → ; StmtList'                      (необязательный ;)
( 4) StmtList'   → Stmt StmtList'                   (после ; следующая инстр.)
( 5) StmtList'   → ε                                (на FOLLOW: END,ELSE,EOF)

( 6) Stmt        → IDENT  {push_var}  AssignTail
( 7) Stmt        → READ ( IDENT  {push_var} LvalIdxTail {op_read} )
( 8) Stmt        → WRITE ( WriteArg WriteTail )
( 9) Stmt        → IF  Cond {if_after_cond}
                       THEN StmtList IfTail
(10) Stmt        → WHILE {while_begin}
                       Cond {while_after_cond}
                       DO StmtList END {while_end}
(11) Stmt        → ARRAY IDENT  {push_var}
                       [ Expr ] {op_decl}

(12) AssignTail  → := Expr {op_assign}
(13) AssignTail  → [ Expr ] {op_index} := Expr {op_assign}

(14) LvalIdxTail → ε
(15) LvalIdxTail → [ Expr ] {op_index}

(16) IfTail      → {if_after_then} ELSE StmtList END {if_end}
(17) IfTail      → END {if_no_else}

(17a) WriteArg   → STRING {op_write_str}      (вывод строкового литерала)
(17b) WriteArg   → Expr   {op_write}          (вывод числа)
(17c) WriteTail  → , WriteArg WriteTail        (ещё один аргумент через запятую)
(17d) WriteTail  → ε                           (конец списка, перед `)`)

(18) Cond        → Expr RelOp Expr {op_rel}

(19) RelOp       → <
(20) RelOp       → >
(21) RelOp       → <=
(22) RelOp       → >=
(23) RelOp       → =
(24) RelOp       → <>

(25) Expr        → Term Expr'
(26) Expr'       → + Term {op_add} Expr'
(27) Expr'       → - Term {op_sub} Expr'
(28) Expr'       → ε

(29) Term        → Fact Term'
(30) Term'       → * Fact {op_mul} Term'
(31) Term'       → / Fact {op_div} Term'
(32) Term'       → ε

(33) Fact        → ( Expr )
(34) Fact        → INT       {push_num}
(35) Fact        → REAL      {push_num}
(36) Fact        → IDENT     {push_var} FactIdTail
(37) Fact        → - Fact    {op_neg}

(38) FactIdTail  → [ Expr ] {op_index} {op_rval}
(39) FactIdTail  → ε         {op_rval}
```

Правила (3), (4), (5) для `StmtList'` — пример того, как в нестрогой
НФГ совмещаются «терминальные» правила и ε-правило: выбор делается по
текущему терминалу (см. таблицу разбора).

### 2.4 FIRST и FOLLOW (для построения таблицы)

| Нетерминал    | FIRST                                              |
|---------------|----------------------------------------------------|
| `Stmt`        | `IDENT`, `READ`, `WRITE`, `IF`, `WHILE`, `ARRAY`   |
| `StmtList`    | то же, что `Stmt`                                  |
| `StmtList'`   | `;` ∪ `FIRST(Stmt)` ∪ {ε}                          |
| `Expr`,`Term`,`Fact` | `(`, `IDENT`, `INT`, `REAL`, `-`            |
| `Cond`        | то же, что `Expr`                                  |
| `RelOp`       | `<`, `>`, `<=`, `>=`, `=`, `<>`                    |
| `IfTail`      | `ELSE`, `END`                                      |
| `WriteArg`    | `STRING` ∪ FIRST(`Expr`)                          |
| `WriteTail`   | `,` ∪ {ε} (FOLLOW: `)`)                            |

| Нетерминал | FOLLOW                                                            |
|------------|-------------------------------------------------------------------|
| `Expr'`    | `)`, `]`, `;`, `THEN`, `DO`, `,`, `< > <= >= = <>`, `END`, `ELSE`, `EOF` |
| `Term'`    | `+`, `-` ∪ FOLLOW(`Expr'`)                                        |
| `Fact`     | `*`, `/` ∪ FOLLOW(`Term'`)                                        |

### 2.5 Таблица разбора

Полная таблица `parseTable[нетерминал][токен] = правило` строится
автоматически в `parser/table.go` (функция `init()`). Используется два
рода данных: для каждой непустой клетки берётся правило из списка выше,
а ε-правило ставится для каждого терминала из FOLLOW соответствующего
нетерминала.

## 3. Связь с магазинным автоматом

Магазин (стек) синтаксического анализатора хранит элементы трёх видов:

* **терминалы** (ожидаемые токены) — снимаются при сопоставлении со
  входным токеном;
* **нетерминалы** — снимаются и заменяются на правую часть правила
  из таблицы;
* **семантические действия** — снимаются и выполняются (генерируют
  элементы ОПС).

Алгоритм работы (см. `parser/parser.go: Parse()`):

```
push EOF, Program
while stack not empty:
    X := pop
    if X is terminal:
        if X = current_token then advance else SYNTAX ERROR
    elif X is action:
        execute(X)            // порождает элементы ОПС
    else:                     // нетерминал
        rule := parseTable[X][current_token]
        if rule is nil then SYNTAX ERROR
        push rule in reverse
```

Это и есть **табличный магазинный автомат** (LL(1)) — в коде нет ни
одного `if` или `switch` по структуре грамматики; вся структура задана
исключительно таблицей.

## 4. Свойство LL(1)

Для каждого нетерминала множества FIRST его правых частей попарно не
пересекаются, а если есть ε-правило — FIRST остальных частей не
пересекается с FOLLOW нетерминала. Для `WriteArg` это выполнено:
`STRING ∉ FIRST(Expr)`, поэтому выбор между двумя альтернативами
однозначен. Это проверено вручную при построении
таблицы и подтверждается отсутствием конфликтов при заполнении
`parseTable` (если бы конфликт был, в `init()` второй `add(...)` для той
же пары `(NT, токен)` затёр бы первый, и тесты на однозначность разбора
выявили бы это).

## 5. Пример вывода

Для строки `x := 1 + 2 * 3;` последовательность правил:

```
Program → StmtList EOF
        → Stmt StmtList' EOF
        → IDENT {push_var} AssignTail StmtList' EOF
        → IDENT {push_var} := Expr {op_assign} StmtList' EOF
        → IDENT {push_var} := Term Expr' {op_assign} ...
        → IDENT {push_var} := Fact Term' Expr' {op_assign} ...
        → IDENT {push_var} := INT {push_num} Term' Expr' {op_assign} ...
        → ... = INT {push_num} ε + Term {op_add} Expr' {op_assign} ...
        → ... = INT {push_num} + Fact Term' {op_add} ε {op_assign} ...
        → ... = INT {push_num} + INT {push_num} * Fact {op_mul} ε {op_add} ε ε
        → ... = INT {push_num} + INT {push_num} * INT {push_num} {op_mul} {op_add}
```

Получаемая ОПС: `x 1 2 3 * + := HALT`. Проверено в тесте
`parser/parser_test.go: TestPrecedence`.
