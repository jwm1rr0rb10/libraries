package apperror

import (
	"context"
	"errors"
	"fmt"
	"log/slog"

	"github.com/getsentry/sentry-go"
	"github.com/jwm1rr0rb10/libraries/backend/golang/logging"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

// GRPCUnaryInterceptor logs failed requests and preserves *AppError.
func GRPCUnaryInterceptor(systemCode string) grpc.UnaryServerInterceptor {
	return func(
		ctx context.Context,
		req interface{},
		info *grpc.UnaryServerInfo,
		handler grpc.UnaryHandler,
	) (resp interface{}, err error) {
		resp, err = handler(ctx, req)
		if err == nil {
			return resp, nil
		}

		var requestAttr slog.Attr
		if stringer, ok := req.(fmt.Stringer); ok {
			requestAttr = logging.StringAttr("request", stringer.String())
		} else {
			requestAttr = logging.StringAttr("request", fmt.Sprintf("%+v", req))
		}

		logging.WithAttrs(ctx, logging.ErrAttr(err), requestAttr).Error("request failed")

		var appErr *AppError
		if errors.As(err, &appErr) {
			return nil, err
		}

		if st, ok := status.FromError(err); ok && st.Code() != codes.Unknown {
			return nil, err
		}

		internalError := NewInternalError(
			systemCode,
			WithMessage("unknown internal system error"),
			WithErr(err),
		).WithTrace(ctx)

		sentry.CaptureException(internalError)

		return nil, internalError
	}
}
