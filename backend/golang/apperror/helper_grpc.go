package apperror

import (
	"fmt"
	"strings"

	"google.golang.org/genproto/googleapis/rpc/errdetails"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

// ErrorInfoFromDetails calls the matching handler based on ErrorInfo.Reason.
func ErrorInfoFromDetails(sErr *status.Status, reasonHandlers map[string]func() error) error {
	for _, detail := range sErr.Details() {
		info, ok := detail.(*errdetails.ErrorInfo)
		if !ok {
			continue
		}

		if handler, ok := reasonHandlers[info.Reason]; ok {
			return handler()
		}
	}

	return nil
}

// FromGRPCStatus reconstructs *AppError from gRPC status (best-effort).
// Uses ErrorInfo to restore SystemCode, Code, Domain, Type and BadRequest fields.
func FromGRPCStatus(s *status.Status) (*AppError, bool) {
	if s == nil {
		return nil, false
	}

	var (
		info   *errdetails.ErrorInfo
		fields ErrorFields
	)

	for _, detail := range s.Details() {
		switch dt := detail.(type) {
		case *errdetails.ErrorInfo:
			info = dt
		case *errdetails.BadRequest:
			if len(dt.FieldViolations) > 0 {
				fields = make(ErrorFields, len(dt.FieldViolations))
				for _, violation := range dt.FieldViolations {
					fields[violation.Field] = violation.Description
				}
			}
		}
	}

	if info == nil {
		return nil, false
	}

	systemCode, code := parseReason(info.Reason)

	ae := &AppError{
		Message:    s.Message(),
		SystemCode: systemCode,
		Code:       code,
		Domain:     info.Domain,
		Fields:     fields,
		Type:       typeFromGRPCCode(s.Code()),
	}

	if traceID := info.Metadata["trace_id"]; traceID != "" {
		ae.TraceID = traceID
	}

	return ae, true
}

func parseReason(reason string) (systemCode string, code uint32) {
	if reason == "" {
		return "", 0
	}

	idx := strings.LastIndex(reason, "-")
	if idx <= 0 {
		return reason, 0
	}

	systemCode = reason[:idx]
	_, _ = fmt.Sscanf(reason[idx+1:], "%d", &code)
	return systemCode, code
}

func typeFromGRPCCode(code codes.Code) Type {
	switch code {
	case codes.NotFound:
		return errNotFoundCode
	case codes.Unauthenticated:
		return errUnauthorizedCode
	case codes.PermissionDenied:
		return errForbiddenCode
	case codes.FailedPrecondition:
		return errConditionFailedCode
	case codes.InvalidArgument:
		return errBadRequestCode
	default:
		return errInternalSystemCode
	}
}
