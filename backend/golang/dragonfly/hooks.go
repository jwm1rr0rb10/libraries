package dragonfly

import (
	"context"
	"log/slog"
	"net"
	"time"

	"github.com/redis/go-redis/v9"
	"github.com/sony/gobreaker"
)

type breakerHook struct {
	breaker *gobreaker.CircuitBreaker
}

func (h *breakerHook) DialHook(next redis.DialHook) redis.DialHook {
	return next
}

func (h *breakerHook) ProcessHook(next redis.ProcessHook) redis.ProcessHook {
	return func(ctx context.Context, cmd redis.Cmder) error {
		_, err := h.breaker.Execute(func() (any, error) {
			return nil, next(ctx, cmd)
		})
		return err
	}
}

func (h *breakerHook) ProcessPipelineHook(next redis.ProcessPipelineHook) redis.ProcessPipelineHook {
	return func(ctx context.Context, cmds []redis.Cmder) error {
		_, err := h.breaker.Execute(func() (any, error) {
			return nil, next(ctx, cmds)
		})
		return err
	}
}

type loggingHook struct{}

func (h *loggingHook) DialHook(next redis.DialHook) redis.DialHook {
	return func(ctx context.Context, network, addr string) (net.Conn, error) {
		slog.Debug("DragonflyDB dial", "network", network, "addr", addr)
		return next(ctx, network, addr)
	}
}

func (h *loggingHook) ProcessHook(next redis.ProcessHook) redis.ProcessHook {
	return func(ctx context.Context, cmd redis.Cmder) error {
		start := time.Now()
		err := next(ctx, cmd)
		dur := time.Since(start)

		if err != nil {
			slog.Warn("DragonflyDB command failed",
				"cmd", cmd.Name(),
				"duration", dur,
				"error", err)
		} else {
			slog.Debug("DragonflyDB command",
				"cmd", cmd.Name(),
				"duration", dur)
		}
		return err
	}
}

func (h *loggingHook) ProcessPipelineHook(next redis.ProcessPipelineHook) redis.ProcessPipelineHook {
	return func(ctx context.Context, cmds []redis.Cmder) error {
		start := time.Now()
		err := next(ctx, cmds)
		dur := time.Since(start)

		if err != nil {
			slog.Warn("DragonflyDB pipeline failed",
				"commands", len(cmds),
				"duration", dur,
				"error", err)
		} else {
			slog.Debug("DragonflyDB pipeline completed",
				"commands", len(cmds),
				"duration", dur)
		}
		return err
	}
}
