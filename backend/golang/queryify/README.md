# QUERYIFY

**gRPC Filters → SFQB Adapter for Go Microservices**

`queryify` is a lightweight, production-ready utility that converts **gRPC protobuf filter messages** into ready-to-use [`sfqb.SFQB`](https://github.com/ogamor69wm1rr0rb/libraries/backend/golang/sfqb) query builders.

It handles:
- Pagination with smart defaults and limits
- Sorting
- Full-text search with minimum length validation
- Operator mapping (`EQ`, `NE`, `LIKE`, `ILIKE`, `IN`, `RANGE`, etc.)
- Automatic table → alias replacement (critical for JOIN queries)
- LIKE/ILIKE value formatting (`%value%`)

Perfect for gRPC services that need clean, safe, and consistent filtering without writing raw SQL.

## Features
- **Zero boilerplate** — functional options pattern
- Full support for all gRPC filter operator types
- Safe table alias replacement for complex JOINs
- Built-in search → OR ILIKE conversion
- Pagination with default/max limits
- Thorough English Godoc documentation
- Type-safe and defensive (validation, trimming, safe defaults)
- Clean separation between gRPC parsing and SQL generation

## Installation

```bash
go get github.com/ogamor69wm1rr0rb/libraries/backend/golang/queryify
```
The library depends on:
- github.com/ogamor69wm1rr0rb/libraries/backend/golang/sfqb
- Your gRPC contracts (github.com/ogamor69wm1rr0rb/contracts/gen/go/common/filter/v1)

After adding the module, run:
```bash
go mod tidy
```

---

## Quick Start
### 1. Basic usage (recommended)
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

## 2. Full example with JOIN support

```go
tables := []*queryify.Table{
	queryify.NewTable("public", "users", "u", "id"),
	queryify.NewTable("public", "orders", "o", "id"),
}

queryify.ReplaceTableToAlias(filters, tables...)

// Now all filters like "users.name" become "u.name"
// and search fields are also updated automatically
```

## Core Concepts
### FiltersConfig + Functional Options
All configuration is done through clean functional options:
```go
queryify.NewFilters(
	queryify.WithPaginator(req, defaultLimit, maxLimit),
	queryify.WithSearcher(req),
	queryify.WithSorter(req),
	queryify.WithSearchFields([]string{"name", "email"}),
	queryify.WithMinSearchSymbols(3),
)
```

## Table Alias Replacement
The most important feature when working with JOINs:

```go
table := queryify.NewTable("public", "products", "p", "id")
fmt.Println(table.From())        // public.products AS p
fmt.Println(table.JoinTablePK(otherTable))
```

### Operator Mapping
Automatic conversion from gRPC enums to `sfqb.Method`:

- `BoolFieldFilter_Operator`
- `StringFieldFilter_Operator` (supports LIKE / ILIKE)
- `IntFieldFilter_Operator`, `FloatFieldFilter_Operator`
- `Array*FieldFilter_Operator` (`IN` / `NIN`)
- `Range*FieldFilter_Operator`

See `MapOperator()` for full list.

## Modifier Functions (call order matters!)

`NewFilters(...)`
`ReplaceTableToAlias(...)` ← must be first if using JOINs
`ReplaceFilterLike(...)` (optional)
`ApplySearchFilters(...)`

---

## API Overview
### Main Functions

| Function                 | Description                              |
|:-------------------------|:-----------------------------------------|
| NewFilters(...)          | Create SFQB from gRPC request            |
| ReplaceTableToAlias(...) | Replace table.field → alias.field        |
| ApplySearchFilters(...)  | Convert search into multiple OR ILIKE    |
| ReplaceFilterLike(...)   | Add % around LIKE/ILIKE values           |                                      |
| MapOperator(...)         | gRPC operator → sfqb.Method              |
| NewTable(...)            | Create table metadata for aliases/JOINs  |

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
The repository contains tests covering:

- All operator mappings
- Pagination defaults and limits
- Search validation
- Table alias replacement
- Edge cases (empty search, invalid names, etc.)
  
Run tests:
```bash
go test ./... -v
```

---

## License

[MIT License](https://github.com/jwm1rr0rb10/libraries/blob/main/backend/golang/LICENSE) – © Raman Zaitsau [@jwm1rrr0rb10](https://github.com/jwm1rr0rb10)

---

## 🙌 Contributions
PRs, issues and suggestions are very welcome!
Feel free to fork, open an issue, or create a pull request 🚀

---

Made with ❤️ for clean and safe Go gRPC backends.