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
	// Send delivers a validated email message.
	Send(msg Message) error

	// SendEmail sends an HTML email.
	// fromName / toName are the display names of the sender and recipient respectively.
	SendEmail(subject, fromName, fromAddr, content, toName, toAddr string) error
}

type mailDialer interface {
	DialAndSend(msgs ...*gomail.Message) error
}

type gomailDialer struct {
	d *gomail.Dialer
}

func (g *gomailDialer) DialAndSend(msgs ...*gomail.Message) error {
	return g.d.DialAndSend(msgs...)
}

// client is the private implementation (not exported).
type client struct {
	dialer mailDialer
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
	tlsConfig = secureTLSConfig(host, tlsConfig)

	d := gomail.NewDialer(host, port, username, password)
	d.TLSConfig = tlsConfig

	return &client{
		dialer: &gomailDialer{d: d},
	}
}

func secureTLSConfig(host string, tlsConfig *tls.Config) *tls.Config {
	if tlsConfig == nil {
		return &tls.Config{
			MinVersion: tls.VersionTLS12,
			ServerName: host,
		}
	}

	cloned := tlsConfig.Clone()
	if cloned.ServerName == "" {
		cloned.ServerName = host
	}
	if cloned.MinVersion == 0 {
		cloned.MinVersion = tls.VersionTLS12
	}

	return cloned
}

// Send delivers the email message.
func (c *client) Send(msg Message) error {
	gm, err := msg.toGomailMessage()
	if err != nil {
		return err
	}

	if err := c.dialer.DialAndSend(gm); err != nil {
		recipient := firstRecipient(msg.To)
		return fmt.Errorf("failed to send email to %s: %w", recipient, err)
	}

	return nil
}

// SendEmail sends the email message using the legacy positional API.
func (c *client) SendEmail(subject, fromName, fromAddr, content, toName, toAddr string) error {
	return c.Send(messageFromLegacy(subject, fromName, fromAddr, content, toName, toAddr))
}

func firstRecipient(to []Address) string {
	if len(to) == 0 {
		return ""
	}
	return to[0].Email
}
