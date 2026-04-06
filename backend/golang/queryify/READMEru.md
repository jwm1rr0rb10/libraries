# QUERYIFY

**gRPC Filters → SFQB Adapter for Go Microservices**

`queryify` — это легковесная, готовая к использованию утилита, которая преобразует **сообщения фильтра protobuf gRPC** в готовые к использованию конструкторы запросов [`sfqb.SFQB`](https://github.com/ogamor69wm1rr0rb/libraries/backend/golang/sfqb).

Она обрабатывает:
- Пагинацию с интеллектуальными значениями по умолчанию и ограничениями
- Сортировку
- Полнотекстовый поиск с проверкой минимальной длины
- Сопоставление операторов (`EQ`, `NE`, `LIKE`, `ILIKE`, `IN`, `RANGE` и т. д.)
- Автоматическую замену таблицы на псевдоним (критично для запросов JOIN)
- Форматирование значений LIKE/ILIKE (`%value%`)

Идеально подходит для gRPC-сервисов, которым необходима чистая, безопасная и согласованная фильтрация без написания необработанных SQL-запросов.

## Особенности
- **Никакого шаблонного кода** — шаблон функциональных опций
- Полная поддержка всех типов операторов фильтрации gRPC
- Безопасная замена псевдонимов таблиц для сложных операций JOIN
- Встроенное преобразование поиска → OR ILIKE
- Пагинация с ограничениями по умолчанию/максимальным значениям
- Подробная документация Godoc на английском языке
- Типобезопасность и защита (проверка, обрезка, безопасные значения по умолчанию)
- Четкое разделение между парсингом gRPC и генерацией SQL-запросов

## Установка

```bash
go get github.com/ogamor69wm1rr0rb/libraries/backend/golang/queryify
```
The library depends on:
- github.com/ogamor69wm1rr0rb/libraries/backend/golang/sfqb
- Your gRPC contracts (github.com/ogamor69wm1rr0rb/contracts/gen/go/common/filter/v1)

После добавления модуля выполните следующую команду:
```bash
go mod tidy
```

---

## Быстрый старт
### 1. Базовое использование (рекомендуется)
```Go
package main

import (
	"fmt"
	"github.com/ogamor69wm1rr0rb/libraries/backend/golang/queryify"
	gRPCCommon "github.com/ogamor69wm1rr0rb/contracts/gen/go/common/filter/v1"
)

func main() {
	// Assume you have a gRPC request
	req := &YourRequest{
		Pagination: &gRPCCommon.Pagination{Limit: 50, Offset: 0},
		Sort:       &gRPCCommon.Sort{Field: "created_at", Desc: true},
		Search:     "iphone",
	}

	filters, err := queryify.NewFilters(
		queryify.WithPaginator(req, 20, 200),
		queryify.WithSorter(req),
		queryify.WithSearcher(req),
		queryify.WithSearchFields([]string{"title", "description", "brand"}),
		queryify.WithMinSearchSymbols(3),
	)
	if err != nil {
		panic(err)
	}

	// Replace table names with aliases (important for JOINs)
	tables := []*queryify.Table{
		queryify.NewTable("public", "products", "p", "id"),
		queryify.NewTable("public", "categories", "c", "id"),
	}
	queryify.ReplaceTableToAlias(filters, tables...)

	// Apply search as OR ILIKE conditions
	queryify.ApplySearchFilters(filters, "%s::text", "%%%s%%")

	// Format LIKE/ILIKE values
	queryify.ReplaceFilterLike(filters, "%%%s%%")

	fmt.Println(filters.String())
	fmt.Println("SQL:", filters.SQL("products"))
}
```

## 2. Полный пример с поддержкой JOIN

```go
tables := []*queryify.Table{
	queryify.NewTable("public", "users", "u", "id"),
	queryify.NewTable("public", "orders", "o", "id"),
}

queryify.ReplaceTableToAlias(filters, tables...)

// Now all filters like "users.name" become "u.name"
// and search fields are also updated automatically
```

## Основные концепции
### FiltersConfig + Функциональные параметры
Вся конфигурация выполняется с помощью понятных функциональных параметров:
```go
queryify.NewFilters(
	queryify.WithPaginator(req, defaultLimit, maxLimit),
	queryify.WithSearcher(req),
	queryify.WithSorter(req),
	queryify.WithSearchFields([]string{"name", "email"}),
	queryify.WithMinSearchSymbols(3),
)
```

## Замена псевдонимов таблиц
Наиболее важная функция при работе с объединениями таблиц (JOIN):

```go
table := queryify.NewTable("public", "products", "p", "id")
fmt.Println(table.From())        // public.products AS p
fmt.Println(table.JoinTablePK(otherTable))
```

### Сопоставление операторов
Автоматическое преобразование из перечислений gRPC в `sfqb.Method`:

- `BoolFieldFilter_Operator`
- `StringFieldFilter_Operator` (supports LIKE / ILIKE)
- `IntFieldFilter_Operator`, `FloatFieldFilter_Operator`
- `Array*FieldFilter_Operator` (`IN` / `NIN`)
- `Range*FieldFilter_Operator`

See `MapOperator()` for full list.

## Функции-модификаторы (порядок вызова имеет значение!)

`NewFilters(...)`
`ReplaceTableToAlias(...)` ← must be first if using JOINs
`ReplaceFilterLike(...)` (optional)
`ApplySearchFilters(...)`

---

## Обзор API
### Основные функции

| Function                 | Description                                                   |
|:-------------------------|:--------------------------------------------------------------|
| NewFilters(...)          | Создание SFQB из запроса gRPC                                 |
| ReplaceTableToAlias(...) | Замените table.field на alias.field                           |
| ApplySearchFilters(...)  | Преобразовать поиск в множественный OR ILIKE                  |
| ReplaceFilterLike(...)   | Добавьте знак % вокруг значений LIKE/ILIKE                    |                                      |
| MapOperator(...)         | gRPC operator → sfqb.Method                                   |
| NewTable(...)            | Создание метаданных таблиц для псевдонимов/соединений (JOIN). |

### Default Constants

- DefaultMinSearchSymbols = 3
- DefaultLimit = 20
- DefaultMaxLimit = 200

---

## Complete Example (gRPC Handler)
```go
func ListProducts(ctx context.Context, req *pb.ListProductsRequest) (*pb.ListProductsResponse, error) {
	filters, err := queryify.NewFilters(
		queryify.WithPaginator(req, 20, 500),
		queryify.WithSorter(req),
		queryify.WithSearcher(req),
		queryify.WithSearchFields([]string{"title", "description"}),
	)
	if err != nil {
		return nil, err
	}

	tables := []*queryify.Table{
		queryify.NewTable("public", "products", "p", "id"),
	}
	queryify.ReplaceTableToAlias(filters, tables...)
	queryify.ApplySearchFilters(filters, "%s::text", "%%%s%%")
	queryify.ReplaceFilterLike(filters, "%%%s%%")

	// Use with your repository / DB layer
	rows, err := repo.Find(ctx, filters)
	// ...
}
```

---

## Testing
В репозитории содержатся тесты, охватывающие:

- Все сопоставления операторов
- Настройки и ограничения пагинации по умолчанию
- Проверка результатов поиска
- Замена псевдонимов таблиц
- Крайние случаи (пустой поиск, недопустимые имена и т. д.)

Run tests:
```bash
go test ./... -v
```

---

## License

[MIT License](https://github.com/jwm1rr0rb10/libraries/blob/main/backend/golang/LICENSE) – © Raman Zaitsau [@jwm1rrr0rb10](https://github.com/jwm1rr0rb10)

---

## 🙌 Вклад
Мы будем рады запросам на слияние (PR), сообщениям об ошибках и предложениям!
Не стесняйтесь создавать форки, открывать сообщения об ошибках или отправлять запросы на слияние 🚀

---

Создано с ❤️ для чистых и безопасных бэкендов Go gRPC.