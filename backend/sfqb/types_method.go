package sfqb

// Method defines SQL comparison operators.
type Method string

// Supported operators.
const (
	EQ     Method = "EQ"     // =
	NE     Method = "NE"     // !=
	GT     Method = "GT"     // >
	LT     Method = "LT"     // <
	GTE    Method = "GTE"    // >=
	LTE    Method = "LTE"    // <=
	LIKE   Method = "LIKE"   // LIKE
	ILIKE  Method = "ILIKE"  // ILIKE
	NLIKE  Method = "NLIKE"  // NOT LIKE
	NILIKE Method = "NILIKE" // NOT ILIKE
	IS     Method = "IS"     // IS
	NOT    Method = "NOT"    // IS NOT
	IN     Method = "IN"     // IN (values)
	NIN    Method = "NIN"    // NOT IN (values)
	Range  Method = "RANGE"
	raw    Method = "raw"
)

// translateMethods maps Method to SQL symbols.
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
