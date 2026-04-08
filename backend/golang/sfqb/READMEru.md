
# SFQB **Легковесный и гибкий конструктор SQL-запросов для Go-сервисов**

`sfqb` — это удобная высокоуровневая обертка над [`github.com/timsolov/rest-query-parser`](https://github.com/timsolov/rest-query-parser), которая упрощает преобразование параметров запроса URL в безопасные, проверенные SQL-условия.

Поддерживает:
- Мощную фильтрацию (EQ, LIKE, IN, RANGE, OR и т. д.)
- Пагинацию (`limit` / `offset`)
- Сортировку (`+field`, `-field`)
- Полнотекстовый поиск
- Пользовательские условия `WHERE` (совместимы с `squirrel.Sqlizer`)
- Простое преобразование в строку SQL + аргументы
- 

Идеально подходит для REST API, gRPC-сервисов или любого бэкенда, которому требуется корректный анализ запросов без необходимости написания SQL-кода вручную.
## Особенности
- **Без шаблонного кода** для анализа URL-адресов с надежной проверкой
- Полная поддержка фильтров по одному значению и массивам
- Расширенные фильтры OR-групп
- Встроенная конфигурация полнотекстового поиска
- Пользовательская инъекция `WHERE` (идеально подходит для сложных объединений или бизнес-логики)
- Типобезопасная спецификация запросов
- Четкое разделение между анализом запросов и генерацией SQL
- Удобочитаемая функция `String()` для отладки
- Документация на 100% английском языке и комментарии godoc

## Installation
```bash
go get github.com/jwm1rr0rb10/libraries/backend/golang/sfqb
```

The library depends on:

- github.com/timsolov/rest-query-parser
- (optional) github.com/Masterminds/squirrel — only if you use SetCustomWhere

After adding the module, run:
```Bash
go mod tidy
```

---

## Quick Start
### 1. Simple usage (manual filters)

```go
package main

import (
	"fmt"
	"github.com/jwm1rr0rb10/libraries/backend/golang/sfqb"
)

func main() {
	qb := sfqb.New()

	qb.AddFilter(
		sfqb.NewFilterField("status", sfqb.EQ, "active"),
		sfqb.NewFilterField("price", sfqb.GTE, 100),
	)

	qb.SetLimit(20)
	qb.SetOffset(40)
	qb.AddSortBy("created_at", true) // DESC

	fmt.Println("WHERE:", qb.Where())
	fmt.Println("Args:", qb.Args())
	fmt.Println("SQL:", qb.SQL("products"))
	// Output example:
	// WHERE: status = ? AND price >= ?
	// Args: [active 100]
	// SQL: SELECT * FROM products WHERE status = ? AND price >= ? ORDER BY created_at DESC LIMIT 20 OFFSET 40
}
```

### 2. Parse from URL (recommended for REST APIs)

```go
package main

import (
	"fmt"
	"net/url"
	"github.com/ogamor69wm1rr0rb/libraries/backend/golang/sfqb"
)

func main() {
	u, _ := url.Parse("http://example.com/api/products?status=active&price:gte=100&sort=-created_at&limit=20")

	spec := sfqb.QuerySpecification{
		IgnoreErrors: false,
		SingleFields: []sfqb.QuerySingleField{
			sfqb.NewQuerySingleField("status", sfqb.StringField, nil),
			sfqb.NewDateQuerySingleField("created_at", sfqb.StringField, "2006-01-02"),
		},
		ArrayFields: []sfqb.QueryArrayField{
			sfqb.NewQueryArrayField("status", sfqb.StringField, "active", "pending"),
		},
		SortFields: sfqb.NewQuerySortFields("created_at", "price", "name"),
	}

	qb, err := sfqb.NewParseURL(u.Query(), spec)
	if err != nil {
		panic(err)
	}

	fmt.Println(qb.String()) // nice debug output
	fmt.Println(qb.SQL("products"))
}
```

## Core Concepts
### QuerySpecification – Define allowed parameters

```go
spec := sfqb.QuerySpecification{
	IgnoreErrors: true, // continue even if some params are invalid
	SingleFields: []sfqb.QuerySingleField{
		sfqb.NewRequiredQuerySingleField("email", sfqb.StringField, nil),
		sfqb.NewDateQuerySingleField("created_at", sfqb.StringField, "2006-01-02"),
	},
	ArrayFields: []sfqb.QueryArrayField{
		sfqb.NewQueryArrayField("role", sfqb.StringField, "admin", "user", "guest"),
	},
	SortFields: sfqb.NewQuerySortFields("id", "name", "created_at"),
}
```

### Filter Methods

| Method  | SQL Operator        | Example                               |
|:--------|:--------------------|:-------------------------------------|
| EQ      | `=`                 | `name:EQ=John`                       |
| NE      | `!=`                | `status:NE=deleted`                  |
| GT      | `>`                 | `price:GT=100`                       |
| LT      | `<`                 | `price:LT=50`                        |
| GTE     | `>=`                | `price:GTE=100`                      |
| LTE     | `<=`                | `price:LTE=500`                      |
| LIKE    | `LIKE`              | `title:LIKE=%apple%`                 |
| ILIKE   | `ILIKE` (Postgres)  | `title:ILIKE=%apple%`                |
| NLIKE   | `NOT LIKE`          | `title:NLIKE=%apple%`                |
| IN      | `IN`                | `status:IN=active,pending`           |
| NIN     | `NOT IN`            | `status:NIN=deleted`                 |
| IS      | `IS`                | `deleted:IS=true`                    |
| NOT     | `IS NOT`            | `deleted:NOT=true`                   |
| RANGE   | `BETWEEN`           | (manual via AddFilter)               |

---

### OR Filters

```go
qb.AddOrFields(
	sfqb.NewFilterField("status", sfqb.EQ, "active"),
	sfqb.NewFilterField("status", sfqb.EQ, "pending"),
)
```

### Full-Text Search

```go
search := sfqb.NewSearch("iphone", "title", "description", "brand")
qb.SetSearch(search)
```

### Custom WHERE (for complex logic)
```go
import "github.com/Masterminds/squirrel"

where := squirrel.And{
	squirrel.Eq{"tenant_id": tenantID},
	squirrel.Expr("created_at > NOW() - INTERVAL '30 days'"),
}

if err := qb.SetCustomWhere(where); err != nil {
	// handle error
}
```

### Pagination & Sorting
```go
qb.SetLimit(50)
qb.SetOffset(100)
qb.AddSortBy("price", false) // ASC
qb.RemoveSort("price")
```

---

## API Overview

### Методы Query Builder

| Method                              | Description                                |
|:------------------------------------|:-------------------------------------------|
| `New()`                             | Create empty builder                       |
| `NewParseURL()`                     | Parse `url.Values` with validation         |
| `AddFilter()`                       | Add AND filters                            |
| `AddOrFields()`                     | Add OR group of filters                    |
| `AddRawFilter()`                    | Add raw SQL condition                      |
| `SetSearch()`                       | Enable full-text search                    |
| `SetCustomWhere()`                  | Inject custom `squirrel.Sqlizer`           |
| `SetLimit()` / `SetOffset()`        | Pagination                                 |
| `AddSortBy()` / `RemoveSort()`      | Sorting                                    |
| `Where()` / `SQL(table)` / `Args()` | Generate SQL                               |
| `String()`                          | Human-readable debug output                |
| `AllFilters()` / `AllSorts()`       | Inspect current state                      |

---

## Complete Example (REST handler)

```go
func ProductsHandler(w http.ResponseWriter, r *http.Request) {
	spec := /* your QuerySpecification */
	qb, err := sfqb.NewParseURL(r.URL.Query(), spec)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	// optional business filters
	qb.AddFilter(sfqb.NewFilterField("tenant_id", sfqb.EQ, currentTenantID))

	sqlStr := qb.SQL("products")
	args := qb.Args()

	// execute with your DB driver...
}
```

---

## Testing
В репозитории содержатся исчерпывающие тесты, охватывающие:

- Анализ URL-адресов с проверкой
- Все типы фильтров
- Логика ИЛИ
- Поиск
- Пользовательский WHERE
- Пагинация / Сортировка
- Крайние случаи

Run tests:
```bash
go test ./...
```

---

## License
[MIT License](https://github.com/jwm1rr0rb10/libraries/blob/main/backend/golang/LICENSE) – © Raman Zaitsau [@jwm1rrr0rb10](https://github.com/jwm1rr0rb10)
---

## 🙌 Contributions
Приветствуются запросы на слияние (PR), сообщения об ошибках и предложения!

Не стесняйтесь создавать форки, открывать сообщения об ошибках или отправлять запросы на слияние 🚀

---

Создано с ❤️ для чистых и безопасных бэкендов на языке Go.