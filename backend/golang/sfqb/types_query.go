package sfqb

import (
	"fmt"
	"time"
)

// QuerySpecification defines the rules for parsing and validating query parameters.
// It includes settings for ignoring errors, allowed single/array fields, and sortable fields.
type QuerySpecification struct {
	IgnoreErrors bool               // If true, parsing errors will be ignored
	SingleFields []QuerySingleField // Allowed single-value query fields (e.g., ?name=John)
	ArrayFields  []QueryArrayField  // Allowed array-value query fields (e.g., ?id=1,2,3)
	SortFields   QuerySortFields    // Allowed fields for sorting (e.g., ?sort=+name,-date)
}

// QueryValidationFunc is a function type to validate query parameter values.
type QueryValidationFunc func(value interface{}) error

// QuerySortField represents a field allowed for sorting (e.g., "name" or "date").
type QuerySortField string

// QuerySortFields is a list of sortable fields.
type QuerySortFields []QuerySortField

// NewQuerySortFields creates a QuerySortFields instance from the provided fields.
func NewQuerySortFields(fields ...QuerySortField) QuerySortFields {
	return fields
}

// Repr converts QuerySortFields to a slice of interfaces for compatibility
// with external libraries (e.g., rest-query-parser).
func (sf QuerySortFields) Repr() []interface{} {
	res := make([]interface{}, len(sf))
	for i, field := range sf {
		res[i] = string(field)
	}
	return res
}

// FieldType defines the data type of a query parameter.
type FieldType string

const (
	// StringField represents string query parameter type
	StringField FieldType = "string"
	// IntField represents integer query parameter type
	IntField FieldType = "int"
	// BoolField represents boolean query parameter type
	BoolField FieldType = "bool"
)

// String returns the string representation of the FieldType.
func (d FieldType) String() string {
	return string(d)
}

// QuerySingleField represents a single-value query parameter configuration.
type QuerySingleField struct {
	Name       string              // Query parameter name (e.g., "name")
	DType      FieldType           // Expected data type (StringField, IntField, etc.)
	Validation QueryValidationFunc // Validation function (e.g., check date format)
	Required   bool                // If true, the parameter is mandatory
}

// DateFormat returns a validation function that checks if the value is a string
// matching the given date format. Safe type assertion is used.
func DateFormat(format string) QueryValidationFunc {
	return func(value interface{}) error {
		str, ok := value.(string)
		if !ok {
			return fmt.Errorf("expected string value for date, got %T", value)
		}
		_, err := time.Parse(format, str)
		return err
	}
}

// NewDateQuerySingleField creates a QuerySingleField for date parameters with format validation.
// Example: NewDateQuerySingleField("created_at", StringField, "2006-01-02").
func NewDateQuerySingleField(name string, dType FieldType, format string) QuerySingleField {
	return QuerySingleField{
		DType:      dType,
		Name:       name,
		Validation: DateFormat(format),
	}
}

// NewQuerySingleField creates a QuerySingleField with optional validation.
// Use nil for `validation` if no custom checks are needed.
func NewQuerySingleField(name string, dType FieldType, validation QueryValidationFunc) QuerySingleField {
	return QuerySingleField{
		DType:      dType,
		Name:       name,
		Validation: validation,
	}
}

// NewRequiredQuerySingleField creates a mandatory QuerySingleField.
func NewRequiredQuerySingleField(name string, dType FieldType, validation QueryValidationFunc) QuerySingleField {
	qsf := NewQuerySingleField(name, dType, validation)
	qsf.Required = true
	return qsf
}

// QueryArrayField represents an array-value query parameter configuration.
// Example: ?status=active,pending → Values: ["active", "pending"]
type QueryArrayField struct {
	Name   string        // Query parameter name (e.g., "status")
	DType  FieldType     // Expected data type of array elements
	Values []interface{} // Allowed values (e.g., ["active", "pending"])
}

// NewQueryArrayField creates a QueryArrayField with allowed values.
func NewQueryArrayField(name string, dType FieldType, values ...interface{}) QueryArrayField {
	return QueryArrayField{
		DType:  dType,
		Name:   name,
		Values: values,
	}
}
