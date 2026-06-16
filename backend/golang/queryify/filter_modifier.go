package queryify

import (
	"fmt"
	"strings"

	"github.com/jwm1rr0rb10/libraries/backend/golang/sfqb"
)

const (
	// namePartsExpected is the expected number of parts when splitting a qualified field name ("table.field").
	namePartsExpected = 2
	// nameSeparator separates table/entity from field name.
	nameSeparator = "."
)

// ReplaceTableToAlias replaces table names with their aliases in filters, sorts
// and search fields. Call this **before** ApplySearchFilters / ReplaceFilterLike
// when using JOINs.
//
// Invalid names (not exactly "table.field") are removed for safety.
func ReplaceTableToAlias(filters sfqb.SFQB, tables ...*Table) {
	if filters == nil {
		return
	}

	// Regular filters
	for _, fltr := range filters.AllFilters() {
		replaceToAlias(filters, fltr.Name, true, tables...)
	}

	// Sorts (separate handling to preserve Desc direction)
	for _, srt := range filters.AllSorts() {
		replaceSortToAlias(filters, srt.By, srt.Desc, tables...)
	}

	// Search fields (important fix)
	replaceSearchFields(filters, tables...)
}

// replaceEntityToAlias returns a new "alias.field" name or the original if no match.
func replaceEntityToAlias(name string, tables []*Table) string {
	split := strings.Split(name, nameSeparator)
	if len(split) != namePartsExpected {
		return name
	}
	entity, field := split[0], split[1]
	for _, t := range tables {
		if t.Name == entity {
			return t.Alias + nameSeparator + field
		}
	}
	return name
}

func replaceToAlias(filters sfqb.SFQB, name string, isFilter bool, tables ...*Table) {
	newName := replaceEntityToAlias(name, tables)
	if newName == name && len(strings.Split(name, nameSeparator)) != namePartsExpected {
		if isFilter {
			filters.RemoveFilter(name)
		} else {
			filters.RemoveSort(name)
		}
		return
	}
	if newName != name && isFilter {
		filters.ReplaceFilterName(name, newName)
	}
}

// replaceSortToAlias removes the old sort and adds a new one with the same direction.
// This is the safe way that doesn't rely on a hypothetical ReplaceSortBy method.
func replaceSortToAlias(filters sfqb.SFQB, oldBy string, desc bool, tables ...*Table) {
	newBy := replaceEntityToAlias(oldBy, tables)
	if newBy == oldBy && len(strings.Split(oldBy, nameSeparator)) != namePartsExpected {
		filters.RemoveSort(oldBy)
		return
	}
	if newBy != oldBy {
		filters.RemoveSort(oldBy)
		filters.AddSortBy(newBy, desc)
	}
}

// replaceSearchFields updates search fields to use aliases and re-creates the Search object.
func replaceSearchFields(filters sfqb.SFQB, tables ...*Table) {
	if !filters.HasSearch() {
		return
	}
	search := filters.Search()
	fields := search.Fields()
	if len(fields) == 0 {
		return
	}
	newFields := make([]string, len(fields))
	for i, f := range fields {
		newFields[i] = replaceEntityToAlias(f, tables)
	}
	filters.SetSearch(sfqb.NewSearch(search.Term(), newFields...))
}

// ApplySearchFilters converts the special search into multiple OR ILIKE conditions.
// Call **after** ReplaceTableToAlias.
func ApplySearchFilters(filters sfqb.SFQB, textFormat, formatter string) {
	if filters == nil || !filters.HasSearch() {
		return
	}

	search := filters.Search()
	searchFilters := make([]sfqb.FilterField, 0, len(search.Fields()))

	for _, field := range search.Fields() {
		fieldNameFormatted := fmt.Sprintf(textFormat, field)
		fieldValueFormatted := fmt.Sprintf(formatter, search.Term())

		searchFilters = append(searchFilters, sfqb.FilterField{
			Name:   fieldNameFormatted,
			Method: sfqb.ILIKE,
			Value:  fieldValueFormatted,
		})
	}

	if len(searchFilters) == 1 {
		filters.AddFilter(searchFilters[0])
		return
	}
	filters.AddOrFields(searchFilters...)
}

// ReplaceFilterLike applies a formatter (usually "%%%s%%") to LIKE/ILIKE values.
// Call **before** ApplySearchFilters to avoid double-formatting.
func ReplaceFilterLike(filters sfqb.SFQB, formatter string) {
	if filters == nil {
		return
	}

	for _, filter := range filters.AllFilters() {
		switch filter.Method {
		case sfqb.ILIKE, sfqb.LIKE:
			val, ok := filter.Value.(string)
			if !ok {
				continue
			}
			filters.ReplaceFilterValue(filter.Name, fmt.Sprintf(formatter, val))
		}
	}
}
