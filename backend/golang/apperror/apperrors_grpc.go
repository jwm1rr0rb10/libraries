package apperror

import (
	"strconv"

	"google.golang.org/genproto/googleapis/rpc/errdetails"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

// GRPCStatus implements the gRPC status interface with rich details.
func (e *AppError) GRPCStatus() *status.Status {
	code := e.grpcCode()
	st := status.New(code, e.Message)

	var withDetails *status.Status
	var err error

	if len(e.Fields) > 0 {
		withDetails, err = st.WithDetails(e.errorInfo(), e.fieldDetails())
	} else {
		withDetails, err = st.WithDetails(e.errorInfo())
	}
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

func (e *AppError) fieldDetails() *errdetails.BadRequest {
	br := &errdetails.BadRequest{}
	for k, v := range e.Fields {
		br.FieldViolations = append(br.FieldViolations, &errdetails.BadRequest_FieldViolation{
			Field:       k,
			Description: v,
		})
	}
	return br
}

func (e *AppError) errorInfo() *errdetails.ErrorInfo {
	metadata := make(map[string]string)
	if e.TraceID != "" {
		metadata["trace_id"] = e.TraceID
	}

	return &errdetails.ErrorInfo{
		Reason:   e.SystemCode + "-" + strconv.FormatUint(uint64(e.Code), 10),
		Domain:   e.Domain,
		Metadata: metadata,
	}
}
