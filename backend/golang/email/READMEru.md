# email

**Простой и безопасный почтовый SMTP-клиент для Go**, построенный на основе `gomail.v2`.

Чистый интерфейс `Client`, корректное форматирование адресов с отображаемыми именами, безопасный TLS по умолчанию и отличная поддержка внедрения зависимостей и тестирования.

---

## Особенности

- Простой интерфейс `Client` (идеально подходит для имитации в тестах и внедрения зависимостей)
- Корректные заголовки `From`/`To` с отображаемыми именами с помощью `SetAddressHeader`
- Поддержка HTML-писем
- Безопасная конфигурация TLS **по умолчанию** (`InsecureSkipVerify: false`)
- Поддержка STARTTLS (порт 587) и SMTPS (порт 465)
- Поддержка пользовательских `tls.Config` через `NewClientWithTLS` (самоподписанные сертификаты и т. д.)
- Чистая обертка ошибок с контекстом
- Полная документация с помощью godoc
- Отсутствие лишнего шаблонного кода

---

## Установка

Если этот пакет находится внутри вашего собственного модуля:

```bash
go get -u github.com/ogamor69wm1rr0rb/libraries/backend/golang/email
```

---

## Quick Start

```go
package main

import (
	"fmt"

	"github.com/ogamor69wm1rr0rb/libraries/backend/golang/email"
)

func main() {
	// Create client (Gmail example — use App Password in production!)
	cl := email.NewClient("smtp.gmail.com", "you@gmail.com", "your-app-password", 587)

	err := cl.SendEmail(
		"Welcome to Our Service!",                  // subject
		"Alex Smith", "noreply@yourcompany.com",    // from name + address
		`<h1>Hello!</h1><p>This is an <strong>HTML</strong> email from Go.</p>`,
		"John Doe", "john.doe@example.com",         // to name + address
	)
	if err != nil {
		fmt.Printf("Failed to send email: %v\n", err)
		return
	}

	fmt.Println("Email sent successfully!")
}
```

---

## API Overview

| Function                                                                                    | Description                                                 |
|:--------------------------------------------------------------------------------------------|:------------------------------------------------------------|
| "NewClient(host, username, password string, port int) Client"                               | Создает клиент с безопасными настройками TLS по умолчанию.  |
| "NewClientWithTLS(host, username, password string, port int, tlsConfig *tls.Config) Client" | Создает клиент с пользовательской конфигурацией TLS.        |
| "Client.SendEmail(subject, fromName, fromAddr, content, toName, toAddr string) error"       | Отправляет HTML-письмо                                      |

---

## Почему именно эта библиотека?

- **Безопасность по умолчанию** — в отличие от большинства примеров быстрого SMTP, которые вы найдете в интернете
- **Чистый и идиоматический Go** — корректный интерфейс, хорошая обработка ошибок, отсутствие глобального состояния
- **Готовность к использованию в продакшене** — корректное форматирование адресов с именами
- **Удобство тестирования** — все зависит только от интерфейса `Client`
- **Намного проще и безопаснее**, чем использовать `gomail.v2` напрямую

---

## License
[MIT License](https://github.com/jwm1rr0rb10/libraries/blob/main/backend/golang/LICENSE) – © Raman Zaitsau [@jwm1rrr0rb10](https://github.com/jwm1rr0rb10)

Создано с ❤️ для более эффективной отправки писем в Go.