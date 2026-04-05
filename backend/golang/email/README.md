# email

**Simple, secure SMTP email client for Go**, built on top of `gomail.v2`.

Clean `Client` interface, proper address formatting with display names, secure TLS by default, and excellent support for dependency injection and testing.

---

## Features

- Simple `Client` interface (perfect for mocking in tests and DI)
- Correct `From`/`To` headers with display names using `SetAddressHeader`
- HTML email support
- Secure TLS configuration **by default** (`InsecureSkipVerify: false`)
- Support for both STARTTLS (port 587) and SMTPS (port 465)
- Custom `tls.Config` support via `NewClientWithTLS` (self-signed certificates, etc.)
- Clean error wrapping with context
- Fully documented with godoc
- Zero unnecessary boilerplate

---

## Installation

If this package lives inside your own module:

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

| Function                                                                                    | Description                                                                |
|:--------------------------------------------------------------------------------------------|:---------------------------------------------------------------------------|
| "NewClient(host, username, password string, port int) Client"                               | Creates a client with secure default TLS settings                          |
| "NewClientWithTLS(host, username, password string, port int, tlsConfig *tls.Config) Client" | Creates a client with custom TLS configuration                             |
| "Client.SendEmail(subject, fromName, fromAddr, content, toName, toAddr string) error"       | Sends an HTML email                                                        |

---

## Why this library?

- **Secure by default** — unlike most quick SMTP examples you find online
- **Clean and idiomatic Go** — proper interface, good error handling, no global state
- **Production ready** — correct address formatting with names
- **Test friendly** — everything depends only on the `Client` interface
- **Much simpler and safer** than using `gomail.v2` directly

---

## License
[MIT License](https://github.com/jwm1rr0rb10/libraries/blob/main/backend/golang/LICENSE) – © Raman Zaitsau [@jwm1rrr0rb10](https://github.com/jwm1rr0rb10)

Made with ❤️ for cleaner Go sent email.