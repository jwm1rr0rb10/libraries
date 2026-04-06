// Package queryify provides utilities to convert gRPC filter messages
// into sfqb query builder objects. It supports pagination, sorting,
// searching, operator mapping, table alias replacement for JOINs,
// and LIKE/ILIKE formatting helpers.
package queryify

// Table holds metadata about a database table.
// Used to generate correct FROM/JOIN clauses and replace table references
// with aliases in filters, sorts and search fields.
type Table struct {
	Schema string // e.g. "public"
	Name   string // e.g. "users"
	Alias  string // e.g. "u"
	PKName string // e.g. "id"
}

// String returns the fully qualified table name "schema.name".
func (t *Table) String() string {
	return t.Schema + "." + t.Name
}

// From returns the SQL fragment for a FROM clause with alias, e.g. "public.users AS u".
func (t *Table) From() string {
	return t.String() + " AS " + t.Alias
}

// JoinTable returns a full JOIN fragment joining this table's PK to another alias.field.
func (t *Table) JoinTable(alias, field string) string {
	return t.From() + " ON " + t.Alias + "." + t.PKName + "=" + alias + "." + field
}

// JoinTablePK returns a JOIN fragment joining two tables on their primary keys.
func (t *Table) JoinTablePK(jt *Table) string {
	if jt == nil {
		return ""
	}
	return t.From() + " ON " + t.Alias + "." + t.PKName + "=" + jt.Alias + "." + jt.PKName
}

// NewTable creates a new Table definition.
func NewTable(schema, name, alias, pk string) *Table {
	return &Table{
		Schema: schema,
		Name:   name,
		Alias:  alias,
		PKName: pk,
	}
}
