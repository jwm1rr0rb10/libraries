package sfqb

// Method defines SQL comparison operators.
type Method string

// Supported operators.
const (
	// EQ represents equality (=)
	EQ Method = "EQ"
	// NE represents not equal (!=)
	NE Method = "NE"
	// GT represents greater than (>)
	GT Method = "GT"
	// LT represents less than (<)
	LT Method = "LT"
	// GTE represents greater than or equal (>=)
	GTE Method = "GTE"
	// LTE represents less than or equal (<=)
	LTE Method = "LTE"
	// LIKE represents SQL LIKE operator
	LIKE Method = "LIKE"
	// ILIKE represents case-insensitive LIKE (PostgreSQL specific)
	ILIKE Method = "ILIKE"
	// NLIKE represents NOT LIKE
	NLIKE Method = "NLIKE"
	// NILIKE represents NOT ILIKE
	NILIKE Method = "NILIKE"
	// IS represents IS operator (for NULL, TRUE, etc.)
	IS Method = "IS"
	// NOT represents IS NOT operator
	NOT Method = "NOT"
	// IN represents IN (value list)
	IN Method = "IN"
	// NIN represents NOT IN (value list)
	NIN Method = "NIN"
	// Range represents range filter (between)
	Range Method = "RANGE"
	// raw is used internally for raw SQL conditions
	raw Method = "raw"
)

// translateMethods maps Method to corresponding SQL operators.
var translateMethods = map[Method]string{
	EQ:     "=",
	NE:     "!=",
	GT:     ">",
	LT:     "<",
	GTE:    ">=",
	LTE:    "<=",
	LIKE:   "LIKE",
	ILIKE:  "ILIKE",
	NLIKE:  "NOT LIKE",
	NILIKE: "NOT ILIKE",
	IS:     "IS",
	NOT:    "IS NOT",
	IN:     "IN",
	NIN:    "NOT IN",
	Range:  "RANGE",
}
