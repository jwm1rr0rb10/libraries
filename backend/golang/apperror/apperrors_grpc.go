package apperror

import (
	"strconv"

	"github.com/golang/protobuf/proto"
	"google.golang.org/genproto/googleapis/rpc/errdetails"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

// GRPCStatus implements the gRPC status interface with rich details.
func (e *AppError) GRPCStatus() *status.Status {
	code := e.grpcCode()
	st := status.New(code, e.Message)

	details := []proto.Message{e.errorInfo()}

	if len(e.Fields) > 0 {
		details = append(details, e.fieldDetails())
	}

	withDetails, err := st.WithDetails(details...)
	if err != nil {
		return st
	}
	return withDetails
}

func (e *AppError) grpcCode() codes.Code {
	switch e.Type {
	case errInternalSystemCode:
		return codes.Internal
	case errBadRequestCode, errValidationCode:
		return codes.InvalidArgument
	case errNotFoundCode:
		return codes.NotFound
	case errUnauthorizedCode:
		return codes.Unauthenticated
	case errForbiddenCode:
		return codes.PermissionDenied
	case errConditionFailedCode:
		return codes.FailedPrecondition
	default:
		return codes.Unknown
	}
}

func (e *AppError) fieldDetails() proto.Message {
	br := &errdetails.BadRequest{}
	for k, v := range e.Fields {
		br.FieldViolations = append(br.FieldViolations, &errdetails.BadRequest_FieldViolation{
			Field:       k,
			Description: v,
		})
	}
	return br
}

func (e *AppError) errorInfo() proto.Message {
	return &errdetails.ErrorInfo{
		Reason:   e.SystemCode + "-" + strconv.FormatUint(uint64(e.Code), 10),
		Domain:   e.Domain,
		Metadata: make(map[string]string),
	}
}
