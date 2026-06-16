package queryify

import "testing"

func TestTableString(t *testing.T) {
	tbl := NewTable("public", "users", "u", "id")
	if got := tbl.String(); got != "public.users" {
		t.Fatalf("String() = %q, want public.users", got)
	}
}

func TestTableFrom(t *testing.T) {
	tbl := NewTable("public", "users", "u", "id")
	if got := tbl.From(); got != "public.users AS u" {
		t.Fatalf("From() = %q, want public.users AS u", got)
	}
}

func TestTableJoinTable(t *testing.T) {
	tbl := NewTable("public", "orders", "o", "id")
	got := tbl.JoinTable("u", "user_id")
	want := "public.orders AS o ON o.id=u.user_id"
	if got != want {
		t.Fatalf("JoinTable() = %q, want %q", got, want)
	}
}

func TestTableJoinTablePK(t *testing.T) {
	left := NewTable("public", "users", "u", "id")
	right := NewTable("public", "profiles", "p", "id")

	got := left.JoinTablePK(right)
	want := "public.users AS u ON u.id=p.id"
	if got != want {
		t.Fatalf("JoinTablePK() = %q, want %q", got, want)
	}

	if left.JoinTablePK(nil) != "" {
		t.Fatal("JoinTablePK(nil) should return empty string")
	}
}
