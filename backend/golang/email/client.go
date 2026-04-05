// Package email provides a simple client for sending emails via SMTP (based on gomail.v2).
package email

import (
	"crypto/tls"
	"fmt"

	"gopkg.in/gomail.v2"
)

// Client is the interface for the email client.
// Use it everywhere you need to send emails (perfect for tests and dependency injection).
type Client interface {
	// SendEmail sends an HTML email.
	// fromName / toName are the display names of the sender and recipient respectively.
	SendEmail(subject, fromName, fromAddr, content, toName, toAddr string) error
}

// client is the private implementation (not exported).
type client struct {
	host      string
	port      int
	username  string // SMTP username (usually the email address)
	password  string
	tlsConfig *tls.Config
}

// NewClient creates a client with secure default settings.
//
// Recommended ports:
//   - 587 — STARTTLS (most popular)
//   - 465 — SMTPS (SSL)
func NewClient(host, username, password string, port int) Client {
	return NewClientWithTLS(host, username, password, port, nil)
}

// NewClientWithTLS creates a client and allows you to pass a custom tls.Config
// (useful for self-signed certificates or special TLS requirements).
func NewClientWithTLS(host, username, password string, port int, tlsConfig *tls.Config) Client {
	if tlsConfig == nil {
		tlsConfig = &tls.Config{
			InsecureSkipVerify: false, // Important: secure by default
		}
	}

	return &client{
		host:      host,
		port:      port,
		username:  username,
		password:  password,
		tlsConfig: tlsConfig,
	}
}

// SendEmail sends the email message.
func (c *client) SendEmail(subject, fromName, fromAddr, content, toName, toAddr string) error {
	m := gomail.NewMessage()

	// Correct way to set name + address (this was the main bug in the original code)
	m.SetAddressHeader("From", fromAddr, fromName)
	m.SetAddressHeader("To", toAddr, toName)

	m.SetHeader("Subject", subject)
	m.SetBody("text/html", content)

	// Configure SMTP connection
	d := gomail.NewDialer(c.host, c.port, c.username, c.password)
	d.TLSConfig = c.tlsConfig

	if err := d.DialAndSend(m); err != nil {
		return fmt.Errorf("failed to send email to %s: %w", toAddr, err)
	}

	return nil
}
