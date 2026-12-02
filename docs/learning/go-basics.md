# Go: основы — конспект к задаче #19

> Конспект для Rails-разработчика, который раньше не писал на Go.
> Читай по порядку, примеры набирай руками в песочнице, не копируй.
> Конспект не заменяет [A Tour of Go](https://go.dev/tour/): Тур даёт синтаксис, конспект объясняет,
> **чем Go думает иначе, чем Ruby**, и что из этого понадобится в проекте.
> Порядок: сначала Тур (кроме Concurrency), потом этот конспект, потом упражнение из `docs/sprints/sprint-02.md`, задача #19.
> Время: ~3 ч на конспект с примерами.

---

## 0. Установка и песочница

Поставь Go 1.27 по [официальной инструкции](https://go.dev/doc/install). Проверь:

```bash
go version          # go version go1.27.x linux/amd64
```

Редактор: расширение **Go** для VS Code (ставит `gopls` — языковой сервер с автодополнением,
переходом к определению и форматированием при сохранении).

Песочница — отдельная папка, **не в проекте**:

```bash
mkdir ~/go-sandbox && cd ~/go-sandbox
go mod init sandbox        # создаёт go.mod — «Gemfile» модуля
```

Создай `main.go`:

```go
package main

import "fmt"

func main() {
	fmt.Println("Возрождение")
}
```

| Команда | Что делает | Аналог в Ruby |
|---|---|---|
| `go run .` | компилирует и сразу запускает | `ruby main.rb` |
| `go build -o app .` | собирает бинарник `app` | — (в Ruby нет компиляции) |
| `go test ./...` | запускает тесты во всех пакетах | `bundle exec rspec` |
| `gofmt -w .` | форматирует код | `rubocop -a`, но без настроек и споров |
| `go vet ./...` | ищет подозрительный код | часть RuboCop (Lint) |
| `go get <модуль>` | добавляет зависимость в `go.mod` | `bundle add` |
| `go mod tidy` | чистит `go.mod` от лишнего | — |

> Форматирование в Go одно на всех: `gofmt` не настраивается. Отступы — табы. Споров о стиле нет, и это фича.

---

## 1. Главная идея: явное лучше магического

**В Rails** многое происходит само: `has_many` создаёт десяток методов, колбэки срабатывают «где-то»,
`method_missing` отвечает на методы, которых нет в коде, автозагрузка находит классы по имени файла.
Пишешь мало, но чтобы понять, что произойдёт, нужно знать фреймворк.

**В Go** почти ничего не происходит само. Нет классов и наследования, нет исключений, нет
метапрограммирования, нет автозагрузки. Если функция что-то вызывает, этот вызов виден в коде.
Пишешь больше, но читаешь проще: код делает ровно то, что написано.

```
Ruby:  мало кода  → много неявного поведения  → «как это вообще работает?»
Go:    больше кода → почти нет неявного       → «скучно, зато понятно»
```

Ещё три отличия, которые чувствуются сразу:

- **Компиляция.** Ошибки типов, неиспользуемые переменные и импорты — это ошибки сборки, а не сюрприз на проде.
- **Статическая типизация.** Тип есть у всего, но часто выводится сам.
- **Один бинарник.** Результат сборки — один файл без зависимостей. На сервере не нужны ни Go, ни гемы.

Если запомнишь только одно: **в Go ценят простой и очевидный код, а не короткий и изящный.**
Когда на ревью я пишу «не по-гошному», обычно речь именно об этом.

📖 [Go Proverbs](https://go-proverbs.github.io/) — короткие принципы языка, перечитывай раз в пару недель.

---

## 2. Переменные, типы и нулевые значения

```go
var title string = "Классический массаж"
var minutes int                 // не инициализирована → 0
price := 2500                   // короткое объявление: тип выводится (int)

const defaultBuffer = 5         // константа

var (
	isActive bool               // false
	note     string             // "" (пустая строка, а не nil!)
)
```

`:=` работает только внутри функций и только когда слева есть хотя бы одна **новая** переменная.

### Нулевые значения вместо `nil`

У каждого типа есть «нулевое значение», и неинициализированная переменная всегда равна ему:

| Тип | Нулевое значение |
|---|---|
| `int`, `float64` | `0` |
| `string` | `""` |
| `bool` | `false` |
| структура | все поля — их нулевые значения |
| указатель, слайс, мапа, интерфейс, функция | `nil` |

> Ruby ↔ Go: в Ruby `nil` может оказаться где угодно, и `NoMethodError: undefined method for nil` — классика.
> В Go строка или число **не могут** быть `nil`. Хорошие типы проектируют так, чтобы нулевое значение было полезным:
> пустой `strings.Builder` или `sync.Mutex` готовы к работе без инициализации.

### Нет неявных преобразований

```go
minutes := 60
var d time.Duration = minutes * time.Minute          // ❌ ошибка: mismatched types int and time.Duration
var d time.Duration = time.Duration(minutes) * time.Minute // ✅ явное преобразование
```

В Ruby `1 + 1.5` просто работает. В Go `int` и `float64` нельзя смешать без явного преобразования.
Это раздражает первую неделю, а потом спасает от целого класса багов.

📖 [Tour: Basics](https://go.dev/tour/basics/1)

---

## 3. Функции и несколько результатов

```go
func formatPrice(rubles int) string {
	return fmt.Sprintf("%d ₽", rubles)
}

// Функция может вернуть несколько значений.
// По соглашению ошибка — последнее.
func parseMinutes(s string) (int, error) {
	n, err := strconv.Atoi(s)
	if err != nil {
		return 0, fmt.Errorf("parse minutes %q: %w", s, err)
	}
	return n, nil
}

minutes, err := parseMinutes("60")
```

- Неиспользуемую переменную компилятор не пропустит. Если значение не нужно, используй `_`: `_, err := ...`
- Функции — обычные значения: их можно передавать и возвращать (аналог блоков и лямбд в Ruby)

```go
func applyDiscount(price int, discount func(int) int) int {
	return discount(price)
}

half := applyDiscount(2500, func(p int) int { return p / 2 })
```

---

## 4. Структуры и методы вместо классов

```go
type Service struct {
	ID              int
	Title           string
	DurationMinutes int
	PriceRub        int
	Description     string // пустая строка = описания нет
}

// Метод — функция с «ресивером» (receiver) перед именем.
func (s Service) Duration() time.Duration {
	return time.Duration(s.DurationMinutes) * time.Minute
}

massage := Service{ID: 1, Title: "Классический массаж", DurationMinutes: 60, PriceRub: 2500}
fmt.Println(massage.Duration()) // 1h0m0s
```

### Видимость — по первой букве

| Имя | Видимость | Аналог в Ruby |
|---|---|---|
| `Service`, `Title`, `Duration()` | экспортируется из пакета (публичное) | `public` |
| `service`, `title`, `duration()` | только внутри своего пакета | `private`, но на уровне пакета, а не класса |

Ключевых слов `public` и `private` нет. Поле `price` с маленькой буквы не увидит другой пакет и
не сможет сериализовать `encoding/json`. Это частая ловушка в первые дни.

### Конструкторы — обычные функции

Конструкторов в языке нет. Есть соглашение: функция `NewXxx`, которая проверяет данные и возвращает готовое значение.

```go
func NewService(title string, minutes, price int) (Service, error) {
	if minutes <= 0 {
		return Service{}, errors.New("duration must be positive")
	}
	return Service{Title: title, DurationMinutes: minutes, PriceRub: price}, nil
}
```

### Ресивер-значение или ресивер-указатель

```go
func (s Service) Label() string { ... }    // ресивер-значение: метод получает КОПИЮ
func (s *Service) Rename(t string) { ... } // ресивер-указатель: метод может менять оригинал
```

Как выбрать:
- метод меняет поля → указатель;
- структура большая (десятки полей) → указатель, чтобы не копировать;
- маленькая неизменяемая структура (например, интервал времени) → значение;
- если хоть один метод типа с указателем, делай указателями все: так проще понимать код.

### Встраивание вместо наследования

Наследования нет. Есть встраивание: поля и методы вложенной структуры становятся доступны снаружи.

```go
type Timestamps struct {
	CreatedAt time.Time
	UpdatedAt time.Time
}

type Appointment struct {
	Timestamps // встроено: appt.CreatedAt работает напрямую
	ID     int
	Status string
}
```

> Ruby ↔ Go: похоже на `include` модуля, но это **композиция**, а не «является».
> `Appointment` не является `Timestamps`, он его содержит.

📖 [Tour: Methods](https://go.dev/tour/methods/1) · [Effective Go: Embedding](https://go.dev/doc/effective_go#embedding)

---

## 5. Указатели — ровно столько, сколько нужно

Указатель — это адрес значения. `&x` берёт адрес, `*p` читает значение по адресу.

```go
func confirm(a *Appointment) {
	a.Status = "confirmed" // меняем оригинал (Go сам разыменовывает при доступе к полю)
}

appt := Appointment{ID: 1, Status: "pending"}
confirm(&appt)
fmt.Println(appt.Status) // confirmed
```

Арифметики указателей нет: это не C.

> Ruby ↔ Go: в Ruby почти всё передаётся по ссылке, и метод может незаметно изменить объект.
> В Go аргументы **всегда копируются**. Хочешь, чтобы функция меняла значение, — передай указатель,
> и это видно в сигнатуре. Явность, опять.

Указатель иногда используют и для «необязательного» значения: `*time.Time` равно `nil`, если времени нет.
В нашем проекте так будет с `NULL`-колонками из БД.

---

## 6. Слайсы и мапы

### Слайсы

Слайс — это «окно» в массив: указатель на начало, длина `len` и ёмкость `cap`.
Массивы фиксированной длины (`[3]int`) в обычном коде почти не встречаются, работаешь со слайсами.

```go
durations := []int{30, 60, 90}
durations = append(durations, 120) // append возвращает новый слайс — ВСЕГДА присваивай результат

for i, d := range durations {      // аналог each_with_index
	fmt.Println(i, d)
}

for _, d := range durations { ... } // индекс не нужен

first := durations[:2]              // [30 60] — срез, без копирования данных
```

Готовые операции — в пакете [`slices`](https://pkg.go.dev/slices):

```go
slices.Sort(durations)
slices.Contains(durations, 60) // true
idx := slices.Index(durations, 90)
```

Привычных `map`, `select`, `reduce` в стандартной библиотеке нет: пишется обычный цикл `for`.
Для Rubyist это непривычно, но цикл читается без сюрпризов.

```go
// select { |s| s.duration_minutes == 60 }
var hourLong []Service
for _, s := range services {
	if s.DurationMinutes == 60 {
		hourLong = append(hourLong, s)
	}
}
```

### ⚠️ Главная ловушка слайсов

Срез **разделяет** память с исходным слайсом. Изменения через один видны через другой:

```go
all := []int{30, 60, 90}
part := all[:2]
part[0] = 45
fmt.Println(all) // [45 60 90] — исходный тоже изменился!
```

Пока ёмкости хватает, `append` пишет в тот же массив. Когда ёмкость кончается, `append` выделяет **новый**
массив и копирует данные. Поэтому иногда изменения видны «снаружи», а иногда нет.
Если нужна независимая копия, используй `slices.Clone(s)`.

📖 [Go Slices: usage and internals](https://go.dev/blog/slices-intro) — обязательно прочитай, это вопрос 3 из упражнения.

### Мапы

```go
prices := map[string]int{
	"Классический": 2500,
	"Спортивный":   3000,
}
prices["Лимфодренаж"] = 3500

price, ok := prices["Шиацу"] // «comma ok»: ok == false, если ключа нет
if !ok {
	fmt.Println("нет такой услуги")
}

delete(prices, "Спортивный")
```

- Порядок обхода `range` по мапе **случайный**, специально. Нужен порядок — отсортируй ключи
- Запись в `nil`-мапу вызывает панику: `var m map[string]int; m["x"] = 1` 💥. Создавай через литерал или `make(map[string]int)`

---

## 7. Ошибки — это значения

Самое большое отличие от Ruby. **Исключений нет.** Функция, которая может не сработать, возвращает `error`
последним результатом, и вызывающий код **сразу** решает, что с ней делать.

```go
service, err := findService(ctx, id)
if err != nil {
	return fmt.Errorf("find service %d: %w", id, err)
}
// дальше service гарантированно валиден
```

`if err != nil` будет в коде очень часто. Это нормально: так видно каждое место, где что-то может пойти не так.

### Оборачивание: добавляй контекст

`%w` оборачивает исходную ошибку, добавляя контекст. Получается цепочка, которую читают как стек:

```
book appointment: find service 42: no rows in result set
```

### Проверка конкретной ошибки

```go
var ErrSlotTaken = errors.New("slot is already taken") // sentinel-ошибка: переменная уровня пакета

func book(...) error {
	...
	return ErrSlotTaken
}

err := book(...)
if errors.Is(err, ErrSlotTaken) { // работает и с обёрнутыми ошибками
	// показать клиенту «время уже заняли»
}
```

- `errors.Is(err, target)` — «это та самая ошибка?», с учётом обёрток. **Не сравнивай через `==`**: обёртка сломает сравнение
- `errors.As(err, &target)` — «есть ли в цепочке ошибка такого типа?» Пригодится для ошибок Postgres (`*pgconn.PgError`) на этапе 3

### А `panic`?

`panic` существует, но это не `raise`. Его используют для **багов программиста** («этого не может быть»),
а не для ожидаемых ситуаций вроде «запись не найдена» или «неверный пароль». В нашем коде `panic`
допустим разве что при старте, если не задан обязательный конфиг.

> Ruby ↔ Go:
> ```ruby
> begin
>   book!(slot)
> rescue SlotTaken
>   flash[:alert] = "Время уже заняли"
> end
> ```
> В Ruby не видно, какие методы внутри `book!` могут бросить исключение и какое.
> В Go это видно по сигнатуре (`error` в результате) и по каждому `if err != nil`.
> Цена — многословность. Плата за читаемость.

📖 [Errors are values](https://go.dev/blog/errors-are-values) · [Working with Errors in Go 1.13](https://go.dev/blog/go1.13-errors)

---

## 8. Интерфейсы

Интерфейс — это набор методов. Тип реализует интерфейс **автоматически**, если у него есть эти методы.
Слова `implements` нет.

```go
type Notifier interface {
	Notify(ctx context.Context, to string, text string) error
}

type TelegramNotifier struct{ botToken string }

func (t TelegramNotifier) Notify(ctx context.Context, to, text string) error {
	// отправка через Bot API
	return nil
}

type EmailNotifier struct{ smtpHost string }

func (e EmailNotifier) Notify(ctx context.Context, to, text string) error {
	// отправка письма
	return nil
}

// Функция не знает и не хочет знать, какой канал ей передали.
func remind(ctx context.Context, n Notifier, to string) error {
	return n.Notify(ctx, to, "Напоминаем о записи завтра в 10:00")
}
```

Это и есть «абстракция каналов уведомлений» из CLAUDE.md, этап 6. Паттерн «стратегия» в Go — просто интерфейс.

### Правила хорошего тона

- **Интерфейсы маленькие.** 1–3 метода. Самые известные в стандартной библиотеке — `io.Reader` и `io.Writer`, в каждом по одному методу
- **Интерфейс объявляет тот, кто его использует, а не тот, кто реализует.** Хендлеру health нужно только `Ping` → он объявляет `type Pinger interface{ Ping(ctx) error }`, хотя у `pgxpool.Pool` методов десятки
- **«Принимай интерфейсы, возвращай структуры».** Функции принимают минимальный интерфейс, а конструкторы возвращают конкретный тип

Что это даёт для тестов: в тест передаётся фейковая структура с нужным методом. Без моков, `allow(...).to receive` и библиотек:

```go
type fakePinger struct{ err error }

func (f fakePinger) Ping(ctx context.Context) error { return f.err }

// в тесте: handler := NewHealthHandler(fakePinger{err: errors.New("db down")})
```

### Полезный встроенный интерфейс: `fmt.Stringer`

```go
type Status string

func (s Status) String() string {
	switch s {
	case "pending":
		return "ожидает подтверждения"
	case "confirmed":
		return "подтверждена"
	default:
		return string(s)
	}
}

fmt.Println(Status("pending")) // ожидает подтверждения — fmt сам вызвал String()
```

> Ruby ↔ Go: похоже на утиную типизацию («если умеет `notify`, значит уведомитель»), но проверяется
> **при компиляции**. Передал объект без нужного метода — сборка упадёт, а не `NoMethodError` на проде.

📖 [Tour: Interfaces](https://go.dev/tour/methods/9) · [Effective Go: Interfaces](https://go.dev/doc/effective_go#interfaces)

---

## 9. Пакеты и модули

```
go-sandbox/
  go.mod                 # module sandbox — имя модуля, версия Go, зависимости
  main.go                # package main — точка входа (func main)
  slots/
    slots.go             # package slots
    slots_test.go        # тесты рядом с кодом
```

```go
// main.go
import "sandbox/slots" // путь = имя модуля + папка

ss, err := slots.Available(...) // обращение через имя пакета
```

- **Пакет = папка.** Все `.go`-файлы в папке — один пакет и видят неэкспортированное друг у друга
- Имя пакета короткое, в нижнем регистре, без `_`: `slots`, `httpapi`, `config`. Не `utils` и не `helpers`
- Имя пакета — часть имени при вызове, поэтому не повторяйся: `slots.Available`, а не `slots.AvailableSlots`
- Папка `internal/` — особая: её пакеты нельзя импортировать **извне** модуля. В проекте весь код будет там
- Циклических импортов быть не может: если `a` импортирует `b`, `b` не может импортировать `a`. Это заставляет продумывать границы пакетов

> Ruby ↔ Go: модуль ≈ гем (`go.mod` ≈ `Gemfile` + `.gemspec`, `go.sum` ≈ `Gemfile.lock`).
> Пакет ≈ Ruby-модуль-неймспейс, но привязан к папке, а не к имени константы.

📖 [How to Write Go Code](https://go.dev/doc/code) · [Organizing a Go module](https://go.dev/doc/modules/layout)

---

## 10. Время: `time.Time` и `time.Duration`

Для проекта это самая важная часть стандартной библиотеки: слоты, интервалы, напоминания.

```go
// Момент времени
start := time.Date(2026, time.November, 20, 10, 0, 0, 0, time.UTC)

// Длительность — отдельный тип (внутри это наносекунды int64)
session := 60 * time.Minute
buffer := 5 * time.Minute

end := start.Add(session + buffer)       // 10:00 + 65 мин → 11:05
fmt.Println(end.Sub(start))              // 1h5m0s — разница двух моментов = Duration
fmt.Println(end.After(start))            // true
fmt.Println(start.Equal(end))            // false — для сравнения используй Equal, а не ==
```

### Часовые пояса

```go
moscow, err := time.LoadLocation("Europe/Moscow")
if err != nil { ... }

local := time.Date(2026, time.November, 20, 10, 0, 0, 0, moscow) // 10:00 по Москве
fmt.Println(local.UTC())                                          // 2026-11-20 07:00:00 +0000 UTC
```

Правило проекта: **внутри и в БД — UTC, перевод в Москву — на границах** (ввод от пользователя, вывод ему).
`time.Time` хранит часовой пояс внутри себя, поэтому один и тот же момент в UTC и в Москве — это
`Equal`, но не `==`.

### Форматирование — «эталонная дата»

Вместо `%Y-%m-%d` в Go пишут **пример даты**. Эталон — `Mon Jan 2 15:04:05 MST 2006`
(запоминалка: 1-2-3-4-5-6 — месяц, день, час, минута, секунда, год).

```go
start.Format("2006-01-02 15:04")   // 2026-11-20 10:00
start.Format(time.RFC3339)         // 2026-11-20T10:00:00Z — этот формат в API

d, err := time.Parse("2006-01-02", "2026-11-20") // разбор строки
```

> Ruby ↔ Go: `Time.zone.parse` + ActiveSupport (`1.hour`, `beginning_of_day`) в Go заменяются
> `time.Date`, `Add`, `Truncate` и явной `*time.Location`. Магии `Time.zone` нет: часовой пояс всегда передаёшь сам.

### Полуоткрытые интервалы

Интервал `[начало, конец)` включает начало и **не включает** конец. Тогда записи 10:00–11:00 и 11:00–12:00
не пересекаются, и это совпадает с поведением `tstzrange` в Postgres. Условие пересечения
`[a1, a2)` и `[b1, b2)`: `a1 < b2 && b1 < a2`. Нарисуй на бумаге 4–5 случаев и убедись сам: это шаг 1 упражнения.

📖 [пакет time](https://pkg.go.dev/time) · [Go by Example: Time](https://gobyexample.com/time) · [Time Formatting](https://gobyexample.com/time-formatting-parsing)

---

## 11. Тесты

Тесты лежат рядом с кодом в файлах `*_test.go` и запускаются `go test ./...`. Фреймворк не нужен.

```go
// price.go
package price

func Format(rub int) string { ... }

// price_test.go
package price

import "testing"

func TestFormat(t *testing.T) {
	got := Format(2500)
	want := "2 500 ₽"
	if got != want {
		t.Errorf("Format(2500) = %q, want %q", got, want)
	}
}
```

- `t.Errorf` — отметить провал и продолжить; `t.Fatalf` — провал и остановить этот тест
- Сообщение в стиле `got X, want Y`. Assert-библиотеки не обязательны (многие команды берут `testify`, мы пока без неё)

### Table-driven тесты — главный стиль Go

Один тест, таблица случаев, цикл. Аналог `context`/`it` с разными входными данными:

```go
func TestFormat(t *testing.T) {
	tests := []struct {
		name string
		rub  int
		want string
	}{
		{name: "тысячи", rub: 2500, want: "2 500 ₽"},
		{name: "меньше тысячи", rub: 900, want: "900 ₽"},
		{name: "ноль", rub: 0, want: "0 ₽"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) { // подтест: в выводе видно, какой случай упал
			if got := Format(tt.rub); got != tt.want {
				t.Errorf("Format(%d) = %q, want %q", tt.rub, got, tt.want)
			}
		})
	}
}
```

Новый случай добавляется одной строкой в таблицу. Пограничные случаи видны все сразу.

```bash
go test ./...                    # все тесты
go test -run TestFormat ./price  # только один тест
go test -v ./...                 # подробный вывод
go test -cover ./...             # покрытие
go test -race ./...              # детектор гонок (пригодится позже)
```

> Ruby ↔ Go: `describe/context/it` → функция `TestXxx` + `t.Run`; `let` → переменные в тесте;
> `expect(x).to eq(y)` → `if x != y { t.Errorf(...) }`; FactoryBot → функции-хелперы `newTestService(t)` с `t.Helper()`.

📖 [Пакет testing](https://pkg.go.dev/testing) · [Table-driven tests](https://go.dev/wiki/TableDrivenTests) · [Go by Example: Testing](https://gobyexample.com/testing-and-benchmarking)

---

## 12. HTTP-сервер: минимум для шага 5

В Go веб-сервер есть в стандартной библиотеке, и для API его обычно хватает.

```go
package main

import (
	"encoding/json"
	"log"
	"net/http"
)

type Service struct {
	Title    string `json:"title"`     // теги задают имена полей в JSON
	PriceRub int    `json:"priceRub"`
}

func listServices(w http.ResponseWriter, r *http.Request) {
	services := []Service{{Title: "Классический массаж", PriceRub: 2500}}

	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(services); err != nil {
		http.Error(w, "encode error", http.StatusInternalServerError)
	}
}

func main() {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /services", listServices) // метод + путь в паттерне (Go 1.22+)
	// mux.HandleFunc("GET /services/{id}", ...)  — r.PathValue("id") внутри хендлера

	log.Fatal(http.ListenAndServe(":8080", mux))
}
```

- Хендлер — это функция `(w http.ResponseWriter, r *http.Request)`: в `w` пишешь ответ, из `r` читаешь запрос
- Query-параметры: `r.URL.Query().Get("date")`
- Поля структуры в JSON попадают, только если они **экспортированы** (с большой буквы)

### Тест без запуска сервера

```go
func TestListServices(t *testing.T) {
	req := httptest.NewRequest(http.MethodGet, "/services", nil)
	rec := httptest.NewRecorder() // «записывает» ответ вместо сети

	listServices(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusOK)
	}
	var got []Service
	if err := json.NewDecoder(rec.Body).Decode(&got); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if len(got) != 1 {
		t.Errorf("len = %d, want 1", len(got))
	}
}
```

> Ruby ↔ Go: `routes.rb` + контроллер → `mux.HandleFunc` + функция; `render json:` → `json.NewEncoder(w).Encode`;
> request spec → `httptest`. В проекте маршруты и разбор запросов будет генерировать `oapi-codegen` (задача #22),
> но внутри это тот же `net/http`.

📖 [Routing enhancements in Go 1.22](https://go.dev/blog/routing-enhancements) · [Go by Example: HTTP Server](https://gobyexample.com/http-server) · [net/http/httptest](https://pkg.go.dev/net/http/httptest)

---

## 13. Горутины и `context` — пока только знакомство

Глубоко в конкурентность в этом спринте не идём, но два понятия встретятся сразу.

**Горутина** — лёгкий поток, запускается словом `go`: `go sendReminder(appt)`.
`net/http` сам обрабатывает **каждый запрос в своей горутине**. Отсюда правило: общие данные между
запросами без синхронизации не меняем (пул БД это уже умеет сам).

**`context.Context`** — «паспорт запроса»: дедлайн, сигнал отмены и значения уровня запроса
(например, текущий пользователь). Передаётся **первым аргументом** во всё, что ходит в сеть или БД:

```go
ctx, cancel := context.WithTimeout(r.Context(), 2*time.Second)
defer cancel() // defer — выполнится при выходе из функции, как ensure в Ruby

if err := db.Ping(ctx); err != nil {
	// база не ответила за 2 секунды или клиент закрыл соединение
}
```

Если клиент закрыл вкладку, `r.Context()` отменяется, и запрос к БД тоже прекращается. В Rails такого механизма нет.

📖 [Tour: Concurrency](https://go.dev/tour/concurrency/1) · [Go Concurrency Patterns: Context](https://go.dev/blog/context)

---

## 14. Шпаргалка Ruby / Rails ↔ Go

| Ruby / Rails | Go | Отличие |
|---|---|---|
| `class` | `struct` + методы | нет наследования, есть встраивание |
| `include Module` | встраивание структуры, интерфейс | композиция вместо «является» |
| `initialize` | функция `NewXxx(...)` | обычная функция, может вернуть ошибку |
| `public` / `private` | `Заглавная` / `строчная` первая буква | видимость на уровне пакета |
| `nil` везде | нулевые значения; `nil` только у указателей, слайсов, мап, интерфейсов | строка не бывает `nil` |
| `raise` / `rescue` | `return err` / `if err != nil` | ошибка — значение, видна в сигнатуре |
| `ensure` | `defer` | выполняется при выходе из функции |
| утиная типизация | интерфейсы (неявные) | проверка при компиляции |
| `Array` | слайс `[]T` | одного типа, `append` возвращает новый слайс |
| `Hash` | `map[K]V` | порядок обхода случайный |
| `each` / `map` / `select` | цикл `for ... range` | без блоков, явно |
| `1.hour`, `Time.zone` | `time.Hour`, `*time.Location` | часовой пояс передаёшь явно |
| `strftime("%Y-%m-%d")` | `Format("2006-01-02")` | формат — пример эталонной даты |
| RSpec `it` | `func TestXxx(t *testing.T)` + `t.Run` | без DSL |
| `Gemfile` / `Gemfile.lock` | `go.mod` / `go.sum` | |
| `bundle exec rubocop -a` | `gofmt` + `golangci-lint` | формат один на всех |
| Puma, многопоточность «где-то там» | горутина на каждый запрос | думаешь о конкурентности явно |

---

## 15. Частые ошибки

| Симптом | Причина |
|---|---|
| `declared and not used` / `imported and not used` | неиспользуемая переменная или импорт — в Go это ошибка сборки. Убери или замени на `_` |
| `invalid operation: minutes * time.Minute (mismatched types int and time.Duration)` | нужно явное преобразование: `time.Duration(minutes) * time.Minute` |
| Метод «изменил» поле, а снаружи всё по-старому | ресивер-значение работает с копией, нужен `*T` |
| После `append` слайс не изменился | результат `append` не присвоен: нужно `s = append(s, x)` |
| Изменил срез — поменялся исходный слайс | срез разделяет память; нужна копия — `slices.Clone` |
| `panic: assignment to entry in nil map` | мапа не создана: `make(map[K]V)` или литерал |
| Поле не попадает в JSON | поле с маленькой буквы — не экспортировано |
| `errors.Is` не находит ошибку | при оборачивании использован `%v` вместо `%w` |
| Два одинаковых времени не равны через `==` | разные часовые пояса внутри `time.Time`; сравнивай через `Equal` |
| Порядок элементов мапы каждый раз разный | так задумано; нужен порядок — сортируй ключи |
| `go: cannot find main module` | команда запущена не в папке с `go.mod` |

---

## 16. Вопросы для самопроверки

Ответь своими словами, прежде чем браться за упражнение. Первые шесть входят в критерии приёмки задачи #19.

1. Чем ресивер-значение отличается от ресивера-указателя? Какой выберешь для интервала времени и почему?
2. Почему в Go ошибки — значения, а не исключения? Что лучше видно в коде по сравнению с `raise`/`rescue`, а что хуже?
3. Что происходит при `append`, когда у слайса кончилась ёмкость? Чем опасно хранить слайс, который вернула чужая функция?
4. Почему `now` лучше передавать параметром, а не вызывать `time.Now()` внутри функции?
5. Интерфейсы в Go реализуются неявно. Чем это похоже на утиную типизацию в Ruby и чем отличается?
6. Зачем хранить время в UTC, если все пользователи в Москве?
7. Почему интерфейс принято объявлять на стороне того, кто его использует?
8. Чем `%w` отличается от `%v` в `fmt.Errorf`?
9. Что будет, если в `main.go` импортировать пакет из `internal/` другого модуля?
10. Почему для сравнения `time.Time` нужен `Equal`, а не `==`?
