package sfqb_rqp

import (
	"fmt"
	"net/url"
	"strconv"
	"strings"

	rqp "github.com/timsolov/rest-query-parser"

	"github.com/ogamor69wm1rr0rb/libraries/backend/golang/sfqb"
)

// SFQB is a high-level query builder wrapping rqp.Query with additional features:
// - Custom WHERE clauses
// - Search support
// - Enhanced OR conditions
type SFQB struct {
	*rqp.Query
	search          sfqb.Search   // Search configuration (if applicable)
	isCustomWhere   bool          // Flag for custom WHERE clause
	customWhere     string        // Custom WHERE SQL string
	customWhereArgs []interface{} // Arguments for custom WHERE
}

// newRqpSQFB creates an SFQB instance from an existing rqp.Query.
func newRqpSQFB(query *rqp.Query) *SFQB {
	return &SFQB{Query: query}
}

// New creates a new empty SFQB instance.
func New() sfqb.SFQB {
	return newRqpSQFB(rqp.New())
}

// NewParseURL constructs SFQB from URL query parameters and a specification.
// Handles validation, sorting, and field type conversions.
func NewParseURL(query url.Values, spec sfqb.QuerySpecification) (sfqb.SFQB, error) {
	q := rqp.New().SetUrlQuery(query)

	// Process single-value fields (e.g., ?name=John)
	for _, field := range spec.SingleFields {
		param := field.Name

		if field.Name != "offset" && field.Name != "limit" {
			param += ":" + field.DType.String() // Add type suffix (e.g., "name:string")
		}
		if field.Required {
			param += ":required" // Mark as required
		}
		q = q.AddValidation(param, rqp.ValidationFunc(field.Validation))
	}

	// Process array fields (e.g., ?status=active,pending)
	for _, field := range spec.ArrayFields {
		q = q.AddValidation(
			field.Name+":"+field.DType.String(),
			rqp.In(field.Values...),
		)
	}

	// Configure allowed sort fields
	q = q.AddValidation("sort", rqp.In(spec.SortFields.Repr()...))

	for _, field := range spec.SortFields {
		q.AddSortBy(string(field), false) // Default sort direction
	}

	res := newRqpSQFB(q)

	if err := res.Query.Parse(); err != nil && !spec.IgnoreErrors {
		return nil, fmt.Errorf("query parsing failed: %w", err)
	}

	return res, nil
}

// SetSearch sets the full-text search configuration.
func (r *SFQB) SetSearch(search sfqb.Search) { r.search = search }

// HasSearch returns true if a search term is configured.
func (r *SFQB) HasSearch() bool { return r.search != nil }

// Search returns the current search configuration.
func (r *SFQB) Search() sfqb.Search { return r.search }

// SetCustomWhere injects a raw SQL WHERE clause using squirrel.Sqlizer.
func (r *SFQB) SetCustomWhere(where sfqb.Sqlizer) error {
	if where == nil {
		r.isCustomWhere = false
		return nil
	}

	sql, args, err := where.ToSql()
	if err != nil {
		return fmt.Errorf("failed to build custom WHERE: %w", err)
	}

	r.customWhere = sql
	r.customWhereArgs = args
	r.isCustomWhere = true

	return nil
}

// AddFilter adds standard filters (AND logic).
func (r *SFQB) AddFilter(fields ...sfqb.FilterField) {
	for _, f := range fields {
		r.Query.AddFilter(f.Name, rqp.Method(f.Method), f.Value)
	}
}

// AddRawFilter adds a raw SQL condition (e.g., "price > 100").
func (r *SFQB) AddRawFilter(condition string) {
	r.Query = r.Query.AddFilterRaw(condition)
}

// AddOrFields adds filters with OR logic.
// Workaround for rqp's single-filter OR limitation (adds and removes a dummy filter if only one condition is passed).
func (r *SFQB) AddOrFields(fields ...sfqb.FilterField) {
	var (
		addedTestFilter bool
		testFilterName  string
	)

	r.Query.AddORFilters(func(q *rqp.Query) {
		for _, f := range fields {
			q.AddFilter(f.Name, rqp.Method(f.Method), f.Value)
		}
		if len(fields) == 1 {
			addedTestFilter = true
			testFilterName = fields[0].Name
			q.AddFilter(testFilterName, rqp.EQ, "test")
		}
	})

	if addedTestFilter {
		r.Query.RemoveFilter(testFilterName)
	}
}

// SetLimit sets the LIMIT for pagination.
func (r *SFQB) SetLimit(limit int) { r.Query.SetLimit(limit) }

// SetOffset sets the OFFSET for pagination.
func (r *SFQB) SetOffset(offset int) { r.Query.SetOffset(offset) }

// AddSortBy adds a sort rule. desc=true for DESC order.
func (r *SFQB) AddSortBy(field string, desc bool) {
	r.Query.AddSortBy(field, desc)
}

// RemoveSort deletes a sort rule by field name.
func (r *SFQB) RemoveSort(field string) {
	filtered := make([]rqp.Sort, 0, len(r.Query.Sorts))
	for _, s := range r.Query.Sorts {
		if s.By != field {
			filtered = append(filtered, rqp.Sort{
				By:   s.By,
				Desc: s.Desc,
			})
		}
	}
	r.Query.Sorts = filtered
}

// RemoveFilter removes one or more filters by name.
func (r *SFQB) RemoveFilter(names ...string) {
	for _, name := range names {
		r.Query.RemoveFilter(name)
	}
}

// HasFilter returns true if the filter exists.
func (r *SFQB) HasFilter(name string) bool { return r.Query.HaveFilter(name) }

// GetFilter retrieves a filter by name.
func (r *SFQB) GetFilter(name string) (sfqb.FilterField, error) {
	f, err := r.Query.GetFilter(name)
	if err != nil {
		return sfqb.FilterField{}, err
	}
	return sfqb.FilterField{
		Name:   f.Name,
		Method: sfqb.Method(f.Method),
		Value:  f.Value,
	}, nil
}

// Order returns the generated ORDER BY clause.
func (r *SFQB) Order() string { return r.Query.Order() }

// Limit returns the current LIMIT value.
func (r *SFQB) Limit() int { return r.Query.Limit }

// Offset returns the current OFFSET value.
func (r *SFQB) Offset() int { return r.Query.Offset }

// ReplaceFilterName renames a filter (e.g., "user" -> "account_id").
func (r *SFQB) ReplaceFilterName(from, to string) {
	r.Query.ReplaceNames(rqp.Replacer{from: to})
}

// AllSorts returns all configured sort rules.
func (r *SFQB) AllSorts() []sfqb.Sort {
	sorts := r.Query.Sorts
	res := make([]sfqb.Sort, len(sorts))
	for i, sort := range sorts {
		res[i] = sfqb.Sort{
			By:   sort.By,
			Desc: sort.Desc,
		}
	}
	return res
}

// AllFilters returns all active filters.
func (r *SFQB) AllFilters() []*sfqb.FilterField {
	rawFilter := r.Query.Filters
	filters := make([]*sfqb.FilterField, len(rawFilter))
	for i, f := range rawFilter {
		filters[i] = &sfqb.FilterField{
			Name:   f.Name,
			Method: sfqb.Method(f.Method),
			Value:  f.Value,
		}
	}
	return filters
}

// String returns a human-readable representation of the query (useful for debugging).
func (r *SFQB) String() string {
	var b strings.Builder
	b.WriteString("SFQB{\n")
	b.WriteString("  WHERE: " + r.Where() + "\n")
	b.WriteString("  Args: " + fmt.Sprintf("%+v", r.Args()) + "\n")
	b.WriteString("  ORDER: " + r.Order() + "\n")
	b.WriteString("  LIMIT: " + strconv.Itoa(r.Limit()) + "\n")
	b.WriteString("  OFFSET: " + strconv.Itoa(r.Offset()) + "\n")

	if len(r.AllSorts()) > 0 {
		b.WriteString("  SORTS: ")
		for i, s := range r.AllSorts() {
			if i > 0 {
				b.WriteString(", ")
			}
			dir := "ASC"
			if s.Desc {
				dir = "DESC"
			}
			b.WriteString(s.By + " " + dir)
		}
		b.WriteString("\n")
	}

	if r.HasSearch() {
		b.WriteString("  SEARCH: term=" + r.Search().Term() + " fields=" + fmt.Sprintf("%v", r.Search().Fields()) + "\n")
	}

	b.WriteString("}")
	return b.String()
}

// Where returns the generated WHERE clause.
func (r *SFQB) Where() string {
	if r.isCustomWhere {
		return r.customWhere
	}
	return r.Query.Where()
}

// SQL returns the full SQL query for the given table.
func (r *SFQB) SQL(table string) string {
	return r.Query.SQL(table)
}

// Args returns the query arguments.
func (r *SFQB) Args() []interface{} {
	if r.isCustomWhere {
		return r.customWhereArgs
	}
	return r.Query.Args()
}

// ReplaceFilterValue replaces the filter value for the given key.
func (r *SFQB) ReplaceFilterValue(key string, to interface{}) {
	for i, filter := range r.Query.Filters {
		if filter.Name == key {
			r.Query.Filters[i].Value = to
		}
	}
}
