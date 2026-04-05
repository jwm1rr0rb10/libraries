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
		if dt, ok := detail.(*errdetails.ErrorInfo); ok {
			for reason, handler := range reasonHandlers {
				if dt.Reason == reason {
					return handler()
				}
			}
		}
	}
	return nil
}

// FromGRPCStatus reconstructs *AppError from gRPC status (best-effort).
// Uses ErrorInfo to restore SystemCode, Code, Domain and Type.
func FromGRPCStatus(s *status.Status) (*AppError, bool) {
	for _, detail := range s.Details() {
		if info, ok := detail.(*errdetails.ErrorInfo); ok {
			// Reason format: "SYSTEMCODE-CODE"
			var code uint32
			// simple parse (you can extend if needed)
			if len(info.Reason) > 0 {
				// ignore parse error for safety
				fmt.Sscanf(info.Reason[strings.LastIndex(info.Reason, "-")+1:], "%d", &code)
			}

			ae := &AppError{
				Message:    s.Message(),
				SystemCode: strings.Split(info.Reason, "-")[0],
				Code:       code,
				Domain:     info.Domain,
				Type:       errInternalSystemCode, // default, can be improved by mapping
			}

			// Try to guess Type from gRPC code
			switch s.Code() {
			case codes.NotFound:
				ae.Type = errNotFoundCode
			case codes.Unauthenticated:
				ae.Type = errUnauthorizedCode
			case codes.PermissionDenied:
				ae.Type = errForbiddenCode
			case codes.FailedPrecondition:
				ae.Type = errConditionFailedCode
			case codes.InvalidArgument:
				ae.Type = errBadRequestCode
			}

			return ae, true
		}
	}
	return nil, false
}
