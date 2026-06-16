package queryify

import (
	"testing"

	"github.com/jwm1rr0rb10/libraries/backend/golang/sfqb"
	"github.com/jwm1rr0rb10/libraries/backend/golang/sfqb/sfqb_rqp"
)

func TestReplaceTableToAliasFilters(t *testing.T) {
	filters := sfqb_rqp.New()
	filters.AddFilter(sfqb.NewFilterField("users.name", sfqb.EQ, "alice"))
	filters.AddFilter(sfqb.NewFilterField("invalid", sfqb.EQ, "x"))

	users := NewTable("public", "users", "u", "id")
	ReplaceTableToAlias(filters, users)

	if !filters.HasFilter("u.name") {
		t.Fatal("expected filter u.name")
	}
	if filters.HasFilter("users.name") {
		t.Fatal("old filter name should be replaced")
	}
	if filters.HasFilter("invalid") {
		t.Fatal("invalid filter name should be removed")
	}
}

func TestReplaceTableToAliasSorts(t *testing.T) {
	filters := sfqb_rqp.New()
	filters.AddSortBy("users.created_at", true)
	filters.AddSortBy("badfield", false)

	users := NewTable("public", "users", "u", "id")
	ReplaceTableToAlias(filters, users)

	sorts := filters.AllSorts()
	if len(sorts) != 1 {
		t.Fatalf("expected 1 sort, got %d", len(sorts))
	}
	if sorts[0].By != "u.created_at" || !sorts[0].Desc {
		t.Fatalf("unexpected sort: %+v", sorts[0])
	}
}

func TestReplaceTableToAliasSearchFields(t *testing.T) {
	filters := sfqb_rqp.New()
	filters.SetSearch(sfqb.NewSearch("alice", "users.name", "users.email"))

	users := NewTable("public", "users", "u", "id")
	ReplaceTableToAlias(filters, users)

	if !filters.HasSearch() {
		t.Fatal("search should remain set")
	}
	fields := filters.Search().Fields()
	if len(fields) != 2 || fields[0] != "u.name" || fields[1] != "u.email" {
		t.Fatalf("unexpected search fields: %v", fields)
	}
}

func TestReplaceTableToAliasNilSafe(t *testing.T) {
	ReplaceTableToAlias(nil, NewTable("public", "users", "u", "id"))
}

func TestApplySearchFiltersSingleField(t *testing.T) {
	filters := sfqb_rqp.New()
	filters.SetSearch(sfqb.NewSearch("alice", "u.name"))

	ApplySearchFilters(filters, "LOWER(%s)", "%%%s%%")

	if !filters.HasFilter("LOWER(u.name)") {
		t.Fatal("expected formatted search filter")
	}
	if filters.Where() != "LOWER(u.name) ILIKE ?" {
		t.Fatalf("unexpected where: %s", filters.Where())
	}
	if len(filters.Args()) != 1 || filters.Args()[0] != "%alice%" {
		t.Fatalf("unexpected args: %v", filters.Args())
	}
}

func TestApplySearchFiltersMultipleFields(t *testing.T) {
	filters := sfqb_rqp.New()
	filters.SetSearch(sfqb.NewSearch("bob", "u.name", "u.email"))

	ApplySearchFilters(filters, "%s", "%%%s%%")

	if filters.Where() != "(u.name ILIKE ? OR u.email ILIKE ?)" {
		t.Fatalf("unexpected where: %s", filters.Where())
	}
	if len(filters.Args()) != 2 {
		t.Fatalf("expected 2 args, got %v", filters.Args())
	}
}

func TestApplySearchFiltersNilSafe(t *testing.T) {
	ApplySearchFilters(nil, "%s", "%%%s%%")

	filters := sfqb_rqp.New()
	ApplySearchFilters(filters, "%s", "%%%s%%")
	if filters.HasFilter("u.name") {
		t.Fatal("no search means no filters added")
	}
}

func TestReplaceFilterLike(t *testing.T) {
	filters := sfqb_rqp.New()
	filters.AddFilter(sfqb.NewFilterField("name", sfqb.ILIKE, "alice"))
	filters.AddFilter(sfqb.NewFilterField("code", sfqb.LIKE, "A1"))
	filters.AddFilter(sfqb.NewFilterField("id", sfqb.EQ, 1))

	ReplaceFilterLike(filters, "%%%s%%")

	name, err := filters.GetFilter("name")
	if err != nil {
		t.Fatal(err)
	}
	if name.Value != "%alice%" {
		t.Fatalf("name value = %v, want %%alice%%", name.Value)
	}

	code, err := filters.GetFilter("code")
	if err != nil {
		t.Fatal(err)
	}
	if code.Value != "%A1%" {
		t.Fatalf("code value = %v, want %%A1%%", code.Value)
	}

	id, err := filters.GetFilter("id")
	if err != nil {
		t.Fatal(err)
	}
	if id.Value != 1 {
		t.Fatalf("non-like filter should be unchanged, got %v", id.Value)
	}
}

func TestReplaceFilterLikeNilSafe(t *testing.T) {
	ReplaceFilterLike(nil, "%%%s%%")
}
