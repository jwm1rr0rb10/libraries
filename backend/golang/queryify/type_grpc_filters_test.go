package queryify

import (
	"errors"
	"testing"

	gRPCCommon "github.com/jwm1rr0rb10/kline_contract/gen/go/common/filter/v1"
)

type mockRequest struct {
	pagination *gRPCCommon.Pagination
	search     string
	sort       *gRPCCommon.Sort
}

func (m *mockRequest) GetPagination() *gRPCCommon.Pagination { return m.pagination }
func (m *mockRequest) GetSearch() string                     { return m.search }
func (m *mockRequest) GetSort() *gRPCCommon.Sort             { return m.sort }

func TestNewFiltersDefaults(t *testing.T) {
	filters, err := NewFilters()
	if err != nil {
		t.Fatal(err)
	}
	if filters.Limit() != DefaultLimit {
		t.Fatalf("limit = %d, want %d", filters.Limit(), DefaultLimit)
	}
	if filters.Offset() != 0 {
		t.Fatalf("offset = %d, want 0", filters.Offset())
	}
}

func TestNewFiltersPaginationSortSearch(t *testing.T) {
	req := &mockRequest{
		pagination: &gRPCCommon.Pagination{Limit: 50, Offset: 10},
		search:     "  alice  ",
		sort:       &gRPCCommon.Sort{Field: "created_at", Desc: true},
	}

	filters, err := NewFilters(
		WithPaginator(req, 20, 200),
		WithSearcher(req),
		WithSorter(req),
		WithSearchFields([]string{"users.name", "users.email"}),
	)
	if err != nil {
		t.Fatal(err)
	}

	if filters.Limit() != 50 {
		t.Fatalf("limit = %d, want 50", filters.Limit())
	}
	if filters.Offset() != 10 {
		t.Fatalf("offset = %d, want 10", filters.Offset())
	}
	if !filters.HasSearch() {
		t.Fatal("expected search")
	}
	if filters.Search().Term() != "alice" {
		t.Fatalf("search term = %q, want alice", filters.Search().Term())
	}

	sorts := filters.AllSorts()
	if len(sorts) != 1 || sorts[0].By != "created_at" || !sorts[0].Desc {
		t.Fatalf("unexpected sorts: %+v", sorts)
	}
}

func TestNewFiltersCapsLimit(t *testing.T) {
	req := &mockRequest{
		pagination: &gRPCCommon.Pagination{Limit: 500},
	}

	filters, err := NewFilters(
		WithPaginator(req, 25, 100),
	)
	if err != nil {
		t.Fatal(err)
	}
	if filters.Limit() != 25 {
		t.Fatalf("limit = %d, want default 25 after cap", filters.Limit())
	}
}

func TestNewFiltersUsesDefaultLimitWhenZero(t *testing.T) {
	req := &mockRequest{
		pagination: &gRPCCommon.Pagination{Limit: 0, Offset: 5},
	}

	filters, err := NewFilters(
		WithPaginator(req, 30, 100),
	)
	if err != nil {
		t.Fatal(err)
	}
	if filters.Limit() != 30 {
		t.Fatalf("limit = %d, want 30", filters.Limit())
	}
	if filters.Offset() != 5 {
		t.Fatalf("offset = %d, want 5", filters.Offset())
	}
}

func TestNewFiltersSearchTooShort(t *testing.T) {
	req := &mockRequest{search: "ab"}

	_, err := NewFilters(
		WithSearcher(req),
		WithSearchFields([]string{"users.name"}),
	)
	if !errors.Is(err, ErrSearchMinSymbols) {
		t.Fatalf("expected ErrSearchMinSymbols, got %v", err)
	}
}

func TestNewFiltersCustomMinSearchSymbols(t *testing.T) {
	req := &mockRequest{search: "ab"}

	filters, err := NewFilters(
		WithSearcher(req),
		WithSearchFields([]string{"users.name"}),
		WithMinSearchSymbols(2),
	)
	if err != nil {
		t.Fatal(err)
	}
	if !filters.HasSearch() {
		t.Fatal("expected search with min symbols = 2")
	}
}

func TestNewFiltersIgnoresEmptySearch(t *testing.T) {
	req := &mockRequest{search: "   "}

	filters, err := NewFilters(
		WithSearcher(req),
		WithSearchFields([]string{"users.name"}),
	)
	if err != nil {
		t.Fatal(err)
	}
	if filters.HasSearch() {
		t.Fatal("whitespace-only search should be ignored")
	}
}

func TestNewFiltersIgnoresSearchWithoutFields(t *testing.T) {
	req := &mockRequest{search: "alice"}

	filters, err := NewFilters(
		WithSearcher(req),
	)
	if err != nil {
		t.Fatal(err)
	}
	if filters.HasSearch() {
		t.Fatal("search without fields should be ignored")
	}
}
