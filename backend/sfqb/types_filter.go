package sfqb

// FilterField represents a single filter condition.
type FilterField struct {
	Name   string      // Database column name
	Method Method      // Comparison operator (EQ, GT, etc.)
	Value  interface{} // Filter value
}

// NewFilterField creates a FilterField instance.
func NewFilterField(name string, method Method, value interface{}) FilterField {
	return FilterField{
		Name:   name,
		Method: method,
		Value:  value,
	}
}
