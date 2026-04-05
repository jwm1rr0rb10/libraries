package apperror

import (
	"context"
	"fmt"
	"log/slog"

	"github.com/getsentry/sentry-go"
	"github.com/ogamor69wm1rr0rb/libraries/backend/golang/logging"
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

		if st := status.Convert(err); st.Code() != codes.Unknown {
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
