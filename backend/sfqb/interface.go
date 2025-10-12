package sfqb

// Sqlizer represents a SQL condition builder.
type Sqlizer interface {
	ToSql() (string, []interface{}, error)
}

// SFQB defines the public API for the query builder.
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

	// Filters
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
