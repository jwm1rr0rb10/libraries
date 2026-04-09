# Redis Client – Production-Grade Go Library

*Надежный, наблюдаемый и готовый к использованию в производственной среде клиент Redis**, созданный на основе `github.com/redis/go-redis/v9`.

Разработан для высоконагруженных сервисов, работающих в Kubernetes/GCP. Включает в себя механизм автоматического отключения, автоматические проверки работоспособности, метрики Prometheus, структурированное логирование и экспоненциальную задержку — и все это при сохранении **100% обратной совместимости** с вашим существующим кодом.

---

## ✨ Features

- **Автоматический выключатель** (`sony/gobreaker`) – защита от каскадных сбоев
- **Фоновые проверки работоспособности** – периодический пинг с метриками Prometheus
- **Наблюдаемость Prometheus** – `redis_availability` + `redis_ping_latency_seconds`
- **Внешний инструмент проверки работоспособности** – простая интеграция с проверками готовности/активности Kubernetes
- **Экспоненциальная задержка** (`cenkalti/backoff/v5`) при первоначальном подключении
- **Структурированное логирование** (`log/slog`) – только уровни отладки и ошибок
- **Дополнительное логирование команд** – отключено по умолчанию (отсутствие спама в логах в продакшене)
- **Поддержка TLS 1.2+**
- Шаблон **Функциональных параметров** – чистая и расширяемая конфигурация
- **Полная совместимость с go-redis/v9** – все методы доступны через встраивание
- **Чистые обертки ошибок** – `ErrZAdd`, `ErrLPush` и т. д.
- **Типобезопасные псевдонимы результатов команд** – никаких критических изменений, если вы когда-либо замените базовый драйвер.

---

## 📦 Installation

```bash
go get github.com/jwm1rr0rb10/libraries/backend/golang/redis
```

---

## 🚀 Quick Start

```go
package main

import (
    "context"
    "log/slog"
    "os"
    "time"

    "github.com/jwm1rr0rb10/libraries/backend/golang/redis"
)

func main() {
    ctx := context.Background()

    cfg := redis.NewRedisConfig(
        "redis-master:6379",        // address
        "super-secret-password",    // password
        0,                          // DB
        false,                      // TLS
        redis.WithTimeoutConfig(5*time.Second, 3*time.Second, 3*time.Second),
        redis.WithPoolConfig(50, 10),
        redis.WithHealthCheckInterval(10*time.Second),
        redis.WithEnableCommandLogging(false), // keep disabled in prod
    )

    client, err := redis.NewClient(ctx, cfg)
    if err != nil {
        slog.Error("Failed to create Redis client", "error", err)
        os.Exit(1)
    }
    defer client.Close()

    // Use exactly like go-redis/v9
    pong, err := client.Ping(ctx).Result()
    if err != nil {
        slog.Error("Redis ping failed", "error", err)
        return
    }
    slog.Info("Redis connected", "pong", pong)
}
```

---

## 📋 Configuration

`NewRedisConfig`

```go
func NewRedisConfig(
    address  string,
    password string,
    db       int,
    isTLS    bool,
    opts     ...redis.Options,
) *redis.Config
```

Вся настройка осуществляется через функциональные параметры (в стиле Google).

### Available Options

| Option                                 | Description                                                    | Default                        |
|:---------------------------------------|:---------------------------------------------------------------|:-------------------------------|
| "WithTimeoutConfig(dial, read, write)" | Connection timeouts                                            | 5s / 3s / 3s                   |
| "WithPoolConfig(size, minIdle)"        | Connection pool settings                                       | 20 / 5                         |
| WithCircuitBreaker(settings)           | Custom circuit breaker config                                  | sensible defaults              | 
| WithHealthCheckInterval(interval)      | Health check frequency                                         | 15s                            |
| "WithHealthChecker(name, checker)"     | "External health reporter (K8s, etc.)"                         | —                              |
| WithEnableCommandLogging(enabled)      | Detailed command logging                                       | false (recommended)            |


#### Example with all options:

```go
cfg := redis.NewRedisConfig(
    "redis:6379", "pass", 0, false,
    redis.WithTimeoutConfig(10*time.Second, 2*time.Second, 2*time.Second),
    redis.WithPoolConfig(100, 20),
    redis.WithHealthCheckInterval(8*time.Second),
    redis.WithHealthChecker("my-service-redis", healthChecker),
    redis.WithEnableCommandLogging(false),
)
```

---

## 🩺 Health Checks & Metrics

- Проверки работоспособности выполняются автоматически в фоновой горутине
- Каждый тик выполняет PING с таймаутом в 2 секунды
- Метрики (Prometheus):
- redis_availability{address,db} – индикатор (1 = доступен, 0 = недоступен)
- redis_ping_latency_seconds{address,db} – гистограмма

Поддержка внешнего средства проверки работоспособности через интерфейс redis.HealthChecker:

```go
type HealthChecker interface {
    SetStatus(name string, status bool)
}
```

---

## 🔄 Circuit Breaker
Использует `sony/gobreaker` для предотвращения перегрузки неисправного экземпляра Redis.

- Применяется при первоначальном подключении
- При необходимости его можно использовать вручную через встроенный прерыватель

Имя по умолчанию: `redis-<address>`

---

## 📝 Logging

- Использует журналы/slog Go 1.21+
- Безопасно для производственной среды: логирование команд отключено по умолчанию
- Ошибки проверки работоспособности ограничиваются
- Паники в фоновых горутинах восстанавливаются и регистрируются

Включайте отладочное логирование только при устранении неполадок:
```go
redis.WithEnableCommandLogging(true)
```

---

## ❌ Error Handling
The library provides convenient wrapped errors:
```go
redis.ErrZAdd(err)
redis.ErrZRange(err)
redis.ErrLPush(err)
redis.ErrRPush(err)
redis.ErrLPop(err)
redis.ErrSAdd(err)
redis.ErrCmd(err, "HGETALL")
```

All errors use `%w` wrapping, so you can do:
```go
if errors.Is(err, redis.Nil) { ... }
```

See `error.go` for the full list.

---

## 🔌 Command Result Aliases (aliases.go)
To make the library future-proof, we provide clean type aliases:
```go
redis.StringCmd
redis.StatusCmd
redis.IntCmd
redis.BoolCmd
redis.FloatCmd
redis.StringSliceCmd
redis.ZSliceCmd
redis.ScanCmd
// redis.StringStringMapCmd  // uncomment if you use HGetAll
```

You can use them exactly as before:

```go
val, err := client.Get(ctx, "key").Result()
```

---

## ⏹️ Graceful Shutdown
```go
client, _ := redis.NewClient(ctx, cfg)
defer client.Close()   // properly closes pool + stops health checks
```

---

## 🧪 Testing
```go
// Example: use a real Redis or miniredis in tests
cfg := redis.NewRedisConfig("localhost:6379", "", 0, false)
client, _ := redis.NewClient(ctx, cfg)
```

---

## 📊 Example Prometheus Metrics
```text
# HELP redis_availability Redis connection availability
# TYPE redis_availability gauge
redis_availability{address="redis-master:6379",db="0"} 1

# HELP redis_ping_latency_seconds Redis ping latency distribution
# TYPE redis_ping_latency_seconds histogram
```

## 🔧 Advanced Usage
### Custom Circuit Breaker
```go
cbSettings := gobreaker.Settings{
Name:          "my-redis",
MaxRequests:   10,
Interval:      30 * time.Second,
Timeout:       5 * time.Second,
ReadyToTrip:   func(counts gobreaker.Counts) bool { return counts.ConsecutiveFailures > 5 },
}
cfg := redis.NewRedisConfig(..., redis.WithCircuitBreaker(cbSettings))
```

---

## 📌 Compatibility

- Go 1.21+
- go-redis/v9
- cenkalti/backoff/v5
- sony/gobreaker
- log/slog (standard library)

---

## 📄 License

[MIT License](https://github.com/jwm1rr0rb10/libraries/blob/main/backend/golang/LICENSE) – © Raman Zaitsau [@jwm1rrr0rb10](https://github.com/jwm1rr0rb10)

---

Made with ❤️ for high-availability services

