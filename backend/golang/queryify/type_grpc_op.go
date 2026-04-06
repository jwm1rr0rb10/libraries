// Package queryify provides utilities to convert gRPC filter messages
// into sfqb query builder objects. This file contains operator mapping
// logic from gRPC enum operators to sfqb.Method.
package queryify

import (
	gRPCCommon "github.com/ogamor69wm1rr0rb/contracts/gen/go/common/filter/v1"
	"github.com/ogamor69wm1rr0rb/libraries/backend/golang/errors"
	"github.com/ogamor69wm1rr0rb/libraries/backend/golang/sfqb"
)

const (
	badOperatorPrefix = "bad operator: "
)

var ErrUnknownOperator = errors.New("unknown operator")

// Operator is a marker interface for any gRPC operator enum.
// It is used only for type switching in MapOperator.
type Operator interface {
	String() string
}

// MapOperator converts any supported gRPC operator enum into the corresponding
// sfqb.Method used by the query builder.
//
// Supported operator types:
//   - BoolFieldFilter_Operator
//   - StringFieldFilter_Operator
//   - StringNumberFieldFilter_Operator
//   - IntFieldFilter_Operator
//   - FloatFieldFilter_Operator
//   - ArrayStringFieldFilter_Operator
//   - ArrayIntFieldFilter_Operator
//   - ArrayFloatFieldFilter_Operator
//   - RangeIntFieldFilter_Operator
//   - RangeStringFieldFilter_Operator
//
// Returns ErrUnknownOperator if the operator type is not recognized.
func MapOperator(op Operator) (sfqb.Method, error) {
	switch o := op.(type) {
	case gRPCCommon.BoolFieldFilter_Operator:
		return mapBoolOperator(o)
	case gRPCCommon.StringFieldFilter_Operator:
		return mapStringOperator(o)
	case gRPCCommon.StringNumberFieldFilter_Operator:
		return mapStringNumberOperator(o)
	case gRPCCommon.IntFieldFilter_Operator:
		return mapIntOperator(o)
	case gRPCCommon.FloatFieldFilter_Operator:
		return mapFloatOperator(o)
	case gRPCCommon.ArrayStringFieldFilter_Operator:
		return mapArrayStringOperator(o)
	case gRPCCommon.ArrayIntFieldFilter_Operator:
		return mapArrayIntOperator(o)
	case gRPCCommon.ArrayFloatFieldFilter_Operator:
		return mapArrayFloatOperator(o)
	case gRPCCommon.RangeIntFieldFilter_Operator:
		return mapRangeIntOperator(o)
	case gRPCCommon.RangeStringFieldFilter_Operator:
		return mapRangeStringOperator(o)
	default:
		return "", ErrUnknownOperator
	}
}

// mapBoolOperator maps boolean field operators.
func mapBoolOperator(op gRPCCommon.BoolFieldFilter_Operator) (sfqb.Method, error) {
	switch op {
	case gRPCCommon.BoolFieldFilter_OPERATOR_EQ:
		return sfqb.EQ, nil
	case gRPCCommon.BoolFieldFilter_OPERATOR_NEQ:
		return sfqb.NE, nil
	case gRPCCommon.BoolFieldFilter_OPERATOR_UNSPECIFIED:
		fallthrough
	default:
		return "", errors.New(badOperatorPrefix + op.String())
	}
}

// mapStringOperator maps string field operators (including LIKE/ILIKE).
func mapStringOperator(op gRPCCommon.StringFieldFilter_Operator) (sfqb.Method, error) {
	switch op {
	case gRPCCommon.StringFieldFilter_OPERATOR_EQ:
		return sfqb.EQ, nil
	case gRPCCommon.StringFieldFilter_OPERATOR_NEQ:
		return sfqb.NE, nil
	case gRPCCommon.StringFieldFilter_OPERATOR_LIKE:
		return sfqb.LIKE, nil
	case gRPCCommon.StringFieldFilter_OPERATOR_ILIKE:
		return sfqb.ILIKE, nil
	case gRPCCommon.StringFieldFilter_OPERATOR_UNSPECIFIED:
		fallthrough
	default:
		return "", errors.New(badOperatorPrefix + op.String())
	}
}

// mapStringNumberOperator maps operators that work with both string and numeric fields
// (used for string fields that contain numbers, e.g. version strings).
func mapStringNumberOperator(op gRPCCommon.StringNumberFieldFilter_Operator) (sfqb.Method, error) {
	switch op {
	case gRPCCommon.StringNumberFieldFilter_OPERATOR_EQ:
		return sfqb.EQ, nil
	case gRPCCommon.StringNumberFieldFilter_OPERATOR_NEQ:
		return sfqb.NE, nil
	case gRPCCommon.StringNumberFieldFilter_OPERATOR_LT:
		return sfqb.LT, nil
	case gRPCCommon.StringNumberFieldFilter_OPERATOR_LTE:
		return sfqb.LTE, nil
	case gRPCCommon.StringNumberFieldFilter_OPERATOR_GT:
		return sfqb.GT, nil
	case gRPCCommon.StringNumberFieldFilter_OPERATOR_GTE:
		return sfqb.GTE, nil
	case gRPCCommon.StringNumberFieldFilter_OPERATOR_UNSPECIFIED:
		fallthrough
	default:
		return "", errors.New(badOperatorPrefix + op.String())
	}
}

// mapIntOperator maps integer field comparison operators.
func mapIntOperator(op gRPCCommon.IntFieldFilter_Operator) (sfqb.Method, error) {
	switch op {
	case gRPCCommon.IntFieldFilter_OPERATOR_EQ:
		return sfqb.EQ, nil
	case gRPCCommon.IntFieldFilter_OPERATOR_NEQ:
		return sfqb.NE, nil
	case gRPCCommon.IntFieldFilter_OPERATOR_LT:
		return sfqb.LT, nil
	case gRPCCommon.IntFieldFilter_OPERATOR_LTE:
		return sfqb.LTE, nil
	case gRPCCommon.IntFieldFilter_OPERATOR_GT:
		return sfqb.GT, nil
	case gRPCCommon.IntFieldFilter_OPERATOR_GTE:
		return sfqb.GTE, nil
	case gRPCCommon.IntFieldFilter_OPERATOR_UNSPECIFIED:
		fallthrough
	default:
		return "", errors.New(badOperatorPrefix + op.String())
	}
}

// mapFloatOperator maps floating-point field comparison operators.
func mapFloatOperator(op gRPCCommon.FloatFieldFilter_Operator) (sfqb.Method, error) {
	switch op {
	case gRPCCommon.FloatFieldFilter_OPERATOR_EQ:
		return sfqb.EQ, nil
	case gRPCCommon.FloatFieldFilter_OPERATOR_NEQ:
		return sfqb.NE, nil
	case gRPCCommon.FloatFieldFilter_OPERATOR_LT:
		return sfqb.LT, nil
	case gRPCCommon.FloatFieldFilter_OPERATOR_LTE:
		return sfqb.LTE, nil
	case gRPCCommon.FloatFieldFilter_OPERATOR_GT:
		return sfqb.GT, nil
	case gRPCCommon.FloatFieldFilter_OPERATOR_GTE:
		return sfqb.GTE, nil
	case gRPCCommon.FloatFieldFilter_OPERATOR_UNSPECIFIED:
		fallthrough
	default:
		return "", errors.New(badOperatorPrefix + op.String())
	}
}

// mapArrayStringOperator maps array string operators (IN / NOT IN).
func mapArrayStringOperator(op gRPCCommon.ArrayStringFieldFilter_Operator) (sfqb.Method, error) {
	switch op {
	case gRPCCommon.ArrayStringFieldFilter_OPERATOR_IN:
		return sfqb.IN, nil
	case gRPCCommon.ArrayStringFieldFilter_OPERATOR_NIN:
		return sfqb.NIN, nil
	case gRPCCommon.ArrayStringFieldFilter_OPERATOR_UNSPECIFIED:
		fallthrough
	default:
		return "", errors.New(badOperatorPrefix + op.String())
	}
}

// mapArrayIntOperator maps array integer operators (IN / NOT IN).
func mapArrayIntOperator(op gRPCCommon.ArrayIntFieldFilter_Operator) (sfqb.Method, error) {
	switch op {
	case gRPCCommon.ArrayIntFieldFilter_OPERATOR_IN:
		return sfqb.IN, nil
	case gRPCCommon.ArrayIntFieldFilter_OPERATOR_NIN:
		return sfqb.NIN, nil
	case gRPCCommon.ArrayIntFieldFilter_OPERATOR_UNSPECIFIED:
		fallthrough
	default:
		return "", errors.New(badOperatorPrefix + op.String())
	}
}

// mapArrayFloatOperator maps array float operators (IN / NOT IN).
func mapArrayFloatOperator(op gRPCCommon.ArrayFloatFieldFilter_Operator) (sfqb.Method, error) {
	switch op {
	case gRPCCommon.ArrayFloatFieldFilter_OPERATOR_IN:
		return sfqb.IN, nil
	case gRPCCommon.ArrayFloatFieldFilter_OPERATOR_NIN:
		return sfqb.NIN, nil
	case gRPCCommon.ArrayFloatFieldFilter_OPERATOR_UNSPECIFIED:
		fallthrough
	default:
		return "", errors.New(badOperatorPrefix + op.String())
	}
}

// mapRangeIntOperator maps range operators for integer fields.
func mapRangeIntOperator(op gRPCCommon.RangeIntFieldFilter_Operator) (sfqb.Method, error) {
	switch op {
	case gRPCCommon.RangeIntFieldFilter_OPERATOR_RANGE:
		return sfqb.Range, nil
	case gRPCCommon.RangeIntFieldFilter_OPERATOR_UNSPECIFIED:
		fallthrough
	default:
		return "", errors.New(badOperatorPrefix + op.String())
	}
}

// mapRangeStringOperator maps range operators for string fields.
func mapRangeStringOperator(op gRPCCommon.RangeStringFieldFilter_Operator) (sfqb.Method, error) {
	switch op {
	case gRPCCommon.RangeStringFieldFilter_OPERATOR_RANGE:
		return sfqb.Range, nil
	case gRPCCommon.RangeStringFieldFilter_OPERATOR_UNSPECIFIED:
		fallthrough
	default:
		return "", errors.New(badOperatorPrefix + op.String())
	}
}
