package queryify

import (
	"strings"

	gRPCCommon "github.com/jwm1rr0rb10/kline_contract/gen/go/common/filter/v1"
	"github.com/jwm1rr0rb10/libraries/backend/golang/errors"
	"github.com/jwm1rr0rb10/libraries/backend/golang/sfqb"
	"github.com/jwm1rr0rb10/libraries/backend/golang/sfqb/sfqb_rqp"
)

const (
	// DefaultMinSearchSymbols prevents overly broad searches.
	DefaultMinSearchSymbols = 3
	// DefaultLimit is used when the request does not specify a limit.
	DefaultLimit = 20
	// DefaultMaxLimit caps the pagination limit to protect the database.
	DefaultMaxLimit = 200
)

var ErrSearchMinSymbols = errors.New("not enough search symbols")

// Paginator abstracts any gRPC message containing pagination data.
type Paginator interface {
	GetPagination() *gRPCCommon.Pagination
}

// Searcher abstracts any gRPC message containing a search term.
type Searcher interface {
	GetSearch() string
}

// Sorter abstracts any gRPC message containing sort configuration.
type Sorter interface {
	GetSort() *gRPCCommon.Sort
}

// FiltersConfig holds all configuration for NewFilters.
type FiltersConfig struct {
	paginator        Paginator
	searcher         Searcher
	sorter           Sorter
	searchFields     []string
	minSearchSymbols int
	defaultLimit     int
	maxLimit         int
}

type FiltersOption func(*FiltersConfig)

// WithMinSearchSymbols sets the minimum search term length.
func WithMinSearchSymbols(val int) FiltersOption {
	return func(f *FiltersConfig) {
		if val > 0 {
			f.minSearchSymbols = val
		}
	}
}

// WithPaginator sets pagination source and limit bounds.
func WithPaginator(p Paginator, defaultLimit, maxLimit int) FiltersOption {
	return func(f *FiltersConfig) {
		f.paginator = p
		if defaultLimit > 0 {
			f.defaultLimit = defaultLimit
		}
		if maxLimit > 0 {
			f.maxLimit = maxLimit
		}
	}
}

func WithSearcher(s Searcher) FiltersOption {
	return func(f *FiltersConfig) { f.searcher = s }
}

func WithSorter(s Sorter) FiltersOption {
	return func(f *FiltersConfig) { f.sorter = s }
}

func WithSearchFields(val []string) FiltersOption {
	return func(f *FiltersConfig) { f.searchFields = val }
}

// NewFilters creates a ready-to-use sfqb.SFQB from gRPC data.
// It applies defaults, caps limits and validates the search term.
func NewFilters(options ...FiltersOption) (sfqb.SFQB, error) {
	config := &FiltersConfig{
		minSearchSymbols: DefaultMinSearchSymbols,
		defaultLimit:     DefaultLimit,
		maxLimit:         DefaultMaxLimit,
	}

	for _, opt := range options {
		opt(config)
	}

	filters := sfqb_rqp.New()

	// Pagination
	if config.paginator != nil && config.paginator.GetPagination() != nil {
		p := config.paginator.GetPagination()
		if lim := int(p.GetLimit()); lim > 0 {
			filters.SetLimit(lim)
		}
		filters.SetOffset(int(p.GetOffset()))
	}
	if filters.Limit() == 0 {
		filters.SetLimit(config.defaultLimit)
	}
	if filters.Limit() > config.maxLimit || filters.Limit() < 0 {
		filters.SetLimit(config.defaultLimit)
	}

	// Sorting
	if config.sorter != nil && config.sorter.GetSort() != nil {
		s := config.sorter.GetSort()
		filters.AddSortBy(s.GetField(), s.GetDesc())
	}

	// Search (with trimming; whitespace-only terms are ignored)
	if config.searcher != nil && len(config.searchFields) > 0 {
		term := strings.TrimSpace(config.searcher.GetSearch())
		if term != "" {
			if len(term) < config.minSearchSymbols {
				return nil, ErrSearchMinSymbols
			}
			filters.SetSearch(sfqb.NewSearch(term, config.searchFields...))
		}
	}

	return filters, nil
}
