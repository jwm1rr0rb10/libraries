package sfqb

// Search defines full-text search parameters.
type Search interface {
	Term() string     // Search query (e.g., "apple")
	Fields() []string // Fields to search in (e.g., ["title", "description"])
}

// SearchData implements the Search interface.
type SearchData struct {
	term   string
	fields []string
}

// NewSearch creates a Search instance.
func NewSearch(term string, fields ...string) Search {
	return &SearchData{term: term, fields: fields}
}

func (s *SearchData) Term() string     { return s.term }
func (s *SearchData) Fields() []string { return s.fields }
