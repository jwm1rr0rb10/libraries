package email

import (
	"fmt"
	"io"
	"net/mail"
	"strings"

	"gopkg.in/gomail.v2"
)

// Address is an email address with an optional display name.
type Address struct {
	Name  string
	Email string
}

// Attachment is a file attached to the email.
type Attachment struct {
	Filename string
	Content  []byte
}

// Message describes an email to send.
type Message struct {
	Subject     string
	From        Address
	To          []Address
	CC          []Address
	BCC         []Address
	ReplyTo     []Address
	HTMLBody    string
	TextBody    string
	attachments []Attachment
}

// MessageOption configures a Message.
type MessageOption func(*Message)

// NewMessage builds a Message using functional options.
func NewMessage(options ...MessageOption) Message {
	msg := Message{}
	for _, opt := range options {
		opt(&msg)
	}
	return msg
}

// WithSubject sets the email subject.
func WithSubject(subject string) MessageOption {
	return func(m *Message) { m.Subject = subject }
}

// WithFrom sets the sender address.
func WithFrom(name, email string) MessageOption {
	return func(m *Message) { m.From = Address{Name: name, Email: email} }
}

// WithTo adds a primary recipient.
func WithTo(name, email string) MessageOption {
	return func(m *Message) {
		m.To = append(m.To, Address{Name: name, Email: email})
	}
}

// WithCC adds a CC recipient.
func WithCC(name, email string) MessageOption {
	return func(m *Message) {
		m.CC = append(m.CC, Address{Name: name, Email: email})
	}
}

// WithBCC adds a BCC recipient.
func WithBCC(name, email string) MessageOption {
	return func(m *Message) {
		m.BCC = append(m.BCC, Address{Name: name, Email: email})
	}
}

// WithReplyTo sets a reply-to address.
func WithReplyTo(name, email string) MessageOption {
	return func(m *Message) {
		m.ReplyTo = append(m.ReplyTo, Address{Name: name, Email: email})
	}
}

// WithHTMLBody sets the HTML body.
func WithHTMLBody(body string) MessageOption {
	return func(m *Message) { m.HTMLBody = body }
}

// WithTextBody sets the plain-text body.
func WithTextBody(body string) MessageOption {
	return func(m *Message) { m.TextBody = body }
}

// WithAttachment adds a file attachment.
func WithAttachment(filename string, content []byte) MessageOption {
	return func(m *Message) {
		m.attachments = append(m.attachments, Attachment{
			Filename: filename,
			Content:  content,
		})
	}
}

// Validate checks that the message has the minimum required fields.
func (m Message) Validate() error {
	if strings.TrimSpace(m.Subject) == "" {
		return ErrEmptySubject
	}

	if strings.TrimSpace(m.From.Email) == "" {
		return ErrEmptyFrom
	}
	if err := validateAddress(m.From); err != nil {
		return err
	}

	if len(m.To) == 0 {
		return ErrNoRecipients
	}

	for _, addr := range append(append(append(m.To, m.CC...), m.BCC...), m.ReplyTo...) {
		if err := validateAddress(addr); err != nil {
			return err
		}
	}

	if strings.TrimSpace(m.HTMLBody) == "" && strings.TrimSpace(m.TextBody) == "" {
		return ErrEmptyBody
	}

	return nil
}

func validateAddress(addr Address) error {
	if strings.TrimSpace(addr.Email) == "" {
		return ErrInvalidAddress
	}

	parsed, err := mail.ParseAddress(formatAddress(addr))
	if err != nil {
		return fmt.Errorf("%w: %s", ErrInvalidAddress, addr.Email)
	}

	if parsed.Address != addr.Email {
		return fmt.Errorf("%w: %s", ErrInvalidAddress, addr.Email)
	}

	return nil
}

func formatAddress(addr Address) string {
	if strings.TrimSpace(addr.Name) == "" {
		return addr.Email
	}

	return fmt.Sprintf("%s <%s>", addr.Name, addr.Email)
}

func (m Message) toGomailMessage() (*gomail.Message, error) {
	if err := m.Validate(); err != nil {
		return nil, err
	}

	gm := gomail.NewMessage()
	gm.SetAddressHeader("From", m.From.Email, m.From.Name)
	gm.SetHeader("Subject", m.Subject)

	if len(m.To) > 0 {
		gm.SetHeader("To", formatAddresses(gm, m.To)...)
	}
	if len(m.CC) > 0 {
		gm.SetHeader("Cc", formatAddresses(gm, m.CC)...)
	}
	if len(m.BCC) > 0 {
		gm.SetHeader("Bcc", formatAddresses(gm, m.BCC)...)
	}
	if len(m.ReplyTo) > 0 {
		gm.SetHeader("Reply-To", formatAddresses(gm, m.ReplyTo)...)
	}

	switch {
	case m.HTMLBody != "" && m.TextBody != "":
		gm.SetBody("text/plain", m.TextBody)
		gm.AddAlternative("text/html", m.HTMLBody)
	case m.HTMLBody != "":
		gm.SetBody("text/html", m.HTMLBody)
	default:
		gm.SetBody("text/plain", m.TextBody)
	}

	for _, attachment := range m.attachments {
		content := attachment.Content
		gm.Attach(attachment.Filename, gomail.SetCopyFunc(func(w io.Writer) error {
			_, err := w.Write(content)
			return err
		}))
	}

	return gm, nil
}

func formatAddresses(gm *gomail.Message, addrs []Address) []string {
	formatted := make([]string, len(addrs))
	for i, addr := range addrs {
		formatted[i] = gm.FormatAddress(addr.Email, addr.Name)
	}
	return formatted
}

func messageFromLegacy(
	subject, fromName, fromAddr, content, toName, toAddr string,
) Message {
	return NewMessage(
		WithSubject(subject),
		WithFrom(fromName, fromAddr),
		WithTo(toName, toAddr),
		WithHTMLBody(content),
	)
}
