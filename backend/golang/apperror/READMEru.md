# apperror **Production-ready библиотека структурированных ошибок для Go-микросервисов с полной поддержкой gRPC и HTTP, богатыми деталями, трассировкой OpenTelemetry и отличным DX.**

Эта библиотека предоставляет чистый, opinionated тип `*AppError`, который идеально работает с gRPC, HTTP, OpenTelemetry, Sentry и JSON API. Она избавляет от бойлерплейта при обработке ошибок и даёт вам стандартизированные, трассируемые и красивые ошибки из коробки.

---

## ✨ Возможности
- **Единый источник правды** — один тип `*AppError` для всего
- **Отличная поддержка gRPC** — автоматический `GRPCStatus()` с `ErrorInfo` (SYSTEMCODE-CODE) и `BadRequest` (field violations)
- **Готово к HTTP** — автоматические HTTP-статусы, JSON-маршалинг и хелпер `FromError()`
- **Полная совместимость** с `errors.Is` / `errors.As` / `errors.Unwrap`
- **Прикрепление trace ID** из OpenTelemetry через `WithTrace(ctx)`
- **gRPC Unary Interceptor** с автоматическим логированием и отчётами в Sentry
- **Удобные хелперы для клиентов** — `FromGRPCStatus()` и `ErrorInfoFromDetails()`
- **Чистый API на функциональных опциях** (`WithMessage`, `WithFields`, `WithCode` и др.)
- **Богатое и читаемое** строковое представление `Error()` (включает код, поля и trace)
- **Нулевые внешние зависимости** кроме стандартных gRPC, protobuf и OpenTelemetry (уже есть в вашем стеке)
- **Production proven**, полностью протестировано и хорошо задокументировано

---

## 📦 Установка
```bash
go get -u github.com/jwm1rr0rb10/libraries/backend/golang/apperror
```

---

## 🚀 Быстрый старт
```go
package main

import (
	"context"
	"net/http"

	"google.golang.org/grpc"
	"github.com/ogamor69wm1rr0rb/libraries/backend/golang/apperror"
)

func main() {
	// Пример на сервере
	err := apperror.NewNotFoundError("PS",
		apperror.WithCode(404),
		apperror.WithMessage("user not found"),
		apperror.WithDomain("users"),
	).WithTrace(ctx).WithFields(apperror.ErrorFields{"user_id": "123"})

	// Ответ gRPC
	return nil, err.GRPCStatus()

	// Ответ HTTP
	if appErr, ok := apperror.FromError(err); ok {
		http.Error(w, string(appErr.Marshal()), appErr.HTTPStatus())
	}
}
```

---

### ⚙️ Конфигурация
Все ошибки создаются через функциональные опции. Глобальная конфигурация не нужна — просто передавайте опции при создании.

### Доступные функции Option

| Option             | Type | Description                                         |
|:-------------------|:-----|:----------------------------------------------------|
| WithMessage(msg)   |string| Человекочитаемое сообщение об ошибке                        |
| WithCode(code)     |uint32| Прикладной код ошибки                     |
| WithDomain(domain) |string| Bounded context / название сервиса (например "payment") |
| WithFields(fields) |ErrorFields| Нарушения по полям                             |
| WithErr(err)       |error| Оборачивание исходной ошибки                              |
| WithTraceID(id)    |string| Ручной trace ID                                   |
| WithTrace(ctx)     |context.Context| Автоматическое извлечение trace ID из OpenTelemetry                 |

## 📝 Основное API
### Cоздание ошибок

```go
err := apperror.NewNotFoundError("PS",
	apperror.WithCode(404),
	apperror.WithMessage("user not found"),
	apperror.WithDomain("users"),
)

err = err.WithTrace(ctx).WithFields(apperror.ErrorFields{
	"user_id": "123",
})
```

### Контекст и трассировка

```go
err = apperror.NewInternalError("SVC", apperror.WithMessage("boom")).
	WithTrace(ctx)   // автоматически добавляет trace_id
```

---

## 🌐 Поддержка HTTP

```go
if appErr, ok := apperror.FromError(err); ok {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(appErr.HTTPStatus())
	w.Write(appErr.Marshal())
}
```

Метод (*AppError).HTTPStatus() автоматически возвращает правильный HTTP-код (400, 404, 500 и т.д.).

---

🔌 Поддержка gRPC
Серверный интерцептор
```go
grpcServer := grpc.NewServer(
	grpc.UnaryInterceptor(apperror.GRPCUnaryInterceptor("MY-SVC")),
)
```

Интерцептор автоматически:

- Логирует упавшие запросы
- Сохраняет оригинальный *AppError
- Превращает неизвестные ошибки в internal и отправляет отчёт в Sentry


### Богатые детали gRPC

Каждый `*AppError` реализует `GRPCStatus()` и включает:

`ErrorInfo` с Reason: `"PS-404"`
`BadRequest` с нарушениями полей (если использовался `WithFields`)

### Хелперы для клиента

```go
st, _ := status.FromError(grpcErr)

// Вариант 1: маппинг на доменную ошибку
mappedErr := apperror.ErrorInfoFromDetails(st, reasonHandlers)

// Вариант 2: восстановить полный *AppError
if ae, ok := apperror.FromGRPCStatus(st); ok {
	// работаем с ae как с обычной AppError
}
```

---

### 🧪 Тестирование
Библиотека содержит полный набор тестов:
```go
go test ./... -v
```

Смотрите `helper_grpc_test.go` для примеров тестирования `GRPCStatus`, `FromGRPCStatus` и цепочек опций.

---

## 🛠️ Лучшие практики

- Всегда используйте WithTrace(ctx) в обработчиках и сервисах
- Предпочитайте WithFields вместо вставки данных в сообщение
- Используйте конкретные конструкторы (NewNotFoundError, NewValidationError и т.д.)
- Позвольте интерцептору обрабатывать неизвестные ошибки — никогда не возвращайте просто errors.New
- На клиентской стороне используйте FromGRPCStatus или ErrorInfoFromDetails для чистого маппинга ошибок
- Включайте Sentry — интерцептор делает это автоматически для неизвестных ошибок

---

## 🤝 Участие в разработке
Будем рады вкладу! Открывайте issues или PR с:

- Примерами HTTP-middleware (Gin, Fiber, Echo)
- Дополнительными клиентскими хелперами
- Расширенным маппингом типов в FromGRPCStatus
- Новыми тестами или бенчмарками
 

---

## 📄 Лицензия
[MIT License](https://github.com/jwm1rr0rb10/libraries/blob/main/backend/golang/LICENSE) – © Raman Zaitsau [@jwm1rrr0rb10](https://github.com/jwm1rr0rb10)

---

Сделано с ❤️ для Go-команд, которые хотят чистую, наблюдаемую и приятную обработку ошибок.