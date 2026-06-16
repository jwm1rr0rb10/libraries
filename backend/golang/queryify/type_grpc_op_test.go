package queryify

import (
	"errors"
	"strings"
	"testing"

	gRPCCommon "github.com/jwm1rr0rb10/kline_contract/gen/go/common/filter/v1"
	"github.com/jwm1rr0rb10/libraries/backend/golang/sfqb"
)

func TestMapOperatorString(t *testing.T) {
	method, err := MapOperator(gRPCCommon.StringFieldFilter_OPERATOR_EQ)
	if err != nil {
		t.Fatal(err)
	}
	if method != sfqb.EQ {
		t.Fatalf("method = %q, want EQ", method)
	}

	method, err = MapOperator(gRPCCommon.StringFieldFilter_OPERATOR_ILIKE)
	if err != nil {
		t.Fatal(err)
	}
	if method != sfqb.ILIKE {
		t.Fatalf("method = %q, want ILIKE", method)
	}
}

func TestMapOperatorInt(t *testing.T) {
	cases := []struct {
		op   gRPCCommon.IntFieldFilter_Operator
		want sfqb.Method
	}{
		{gRPCCommon.IntFieldFilter_OPERATOR_EQ, sfqb.EQ},
		{gRPCCommon.IntFieldFilter_OPERATOR_NEQ, sfqb.NE},
		{gRPCCommon.IntFieldFilter_OPERATOR_LT, sfqb.LT},
		{gRPCCommon.IntFieldFilter_OPERATOR_LTE, sfqb.LTE},
		{gRPCCommon.IntFieldFilter_OPERATOR_GT, sfqb.GT},
		{gRPCCommon.IntFieldFilter_OPERATOR_GTE, sfqb.GTE},
	}

	for _, c := range cases {
		method, err := MapOperator(c.op)
		if err != nil {
			t.Fatalf("op %v: %v", c.op, err)
		}
		if method != c.want {
			t.Fatalf("op %v: method = %q, want %q", c.op, method, c.want)
		}
	}
}

func TestMapOperatorArrayAndRange(t *testing.T) {
	method, err := MapOperator(gRPCCommon.ArrayStringFieldFilter_OPERATOR_IN)
	if err != nil || method != sfqb.IN {
		t.Fatalf("IN: method=%q err=%v", method, err)
	}

	method, err = MapOperator(gRPCCommon.ArrayIntFieldFilter_OPERATOR_NIN)
	if err != nil || method != sfqb.NIN {
		t.Fatalf("NIN: method=%q err=%v", method, err)
	}

	method, err = MapOperator(gRPCCommon.RangeIntFieldFilter_OPERATOR_RANGE)
	if err != nil || method != sfqb.Range {
		t.Fatalf("Range: method=%q err=%v", method, err)
	}
}

func TestMapOperatorUnspecified(t *testing.T) {
	_, err := MapOperator(gRPCCommon.BoolFieldFilter_OPERATOR_UNSPECIFIED)
	if err == nil {
		t.Fatal("expected error for unspecified operator")
	}
	if !strings.HasPrefix(err.Error(), badOperatorPrefix) {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestMapOperatorUnknownType(t *testing.T) {
	_, err := MapOperator(fakeOperator("x"))
	if !errors.Is(err, ErrUnknownOperator) {
		t.Fatalf("expected ErrUnknownOperator, got %v", err)
	}
}

type fakeOperator string

func (f fakeOperator) String() string { return string(f) }
