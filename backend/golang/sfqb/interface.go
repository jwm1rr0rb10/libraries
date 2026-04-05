package sfqb

// Sqlizer represents a SQL condition builder.
// It is typically implemented by libraries like squirrel.
type Sqlizer interface {
	ToSql() (string, []interface{}, error)
}

// SFQB defines the public API for the query builder.
// It provides methods for filters, pagination, sorting, full-text search and SQL generation.
type SFQB interface {
	// Filters
	AddFilter(...FilterField)
	AddRawFilter(string)
	AddOrFields(...FilterField)

	// Pagination
	SetLimit(int)
	SetOffset(int)

	// Sorting
	AddSortBy(string, bool)
	RemoveSort(string)
	AllSorts() []Sort

	// Search
	SetSearch(Search)
	Search() Search
	HasSearch() bool

	// Metadata
	Limit() int
	Offset() int
	Order() string

	// Filters management
	RemoveFilter(...string)
	GetFilter(string) (FilterField, error)
	HasFilter(string) bool
	AllFilters() []*FilterField
	String() string
	ReplaceFilterName(string, string)
	ReplaceFilterValue(string, interface{})

	// Custom WHERE
	SetCustomWhere(Sqlizer) error
	Where() string
	SQL(string) string
	Args() []interface{}
}
