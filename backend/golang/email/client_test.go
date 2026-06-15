package email

import (
	"crypto/tls"
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gopkg.in/gomail.v2"
)

type mockDialer struct {
	messages []*gomail.Message
	err      error
}

func (m *mockDialer) DialAndSend(msgs ...*gomail.Message) error {
	m.messages = append(m.messages, msgs...)
	return m.err
}

func newTestClient(d mailDialer) Client {
	return &client{dialer: d}
}

func TestMessageValidate(t *testing.T) {
	valid := NewMessage(
		WithSubject("Hello"),
		WithFrom("Sender", "sender@example.com"),
		WithTo("Recipient", "recipient@example.com"),
		WithHTMLBody("<p>hi</p>"),
	)
	require.NoError(t, valid.Validate())

	tests := []struct {
		name    string
		message Message
		wantErr error
	}{
		{
			name: "empty subject",
			message: NewMessage(
				WithFrom("Sender", "sender@example.com"),
				WithTo("Recipient", "recipient@example.com"),
				WithHTMLBody("<p>hi</p>"),
			),
			wantErr: ErrEmptySubject,
		},
		{
			name: "empty from",
			message: NewMessage(
				WithSubject("Hello"),
				WithTo("Recipient", "recipient@example.com"),
				WithHTMLBody("<p>hi</p>"),
			),
			wantErr: ErrEmptyFrom,
		},
		{
			name: "no recipients",
			message: NewMessage(
				WithSubject("Hello"),
				WithFrom("Sender", "sender@example.com"),
				WithHTMLBody("<p>hi</p>"),
			),
			wantErr: ErrNoRecipients,
		},
		{
			name: "empty body",
			message: NewMessage(
				WithSubject("Hello"),
				WithFrom("Sender", "sender@example.com"),
				WithTo("Recipient", "recipient@example.com"),
			),
			wantErr: ErrEmptyBody,
		},
		{
			name: "invalid recipient",
			message: NewMessage(
				WithSubject("Hello"),
				WithFrom("Sender", "sender@example.com"),
				WithTo("Recipient", "not-an-email"),
				WithHTMLBody("<p>hi</p>"),
			),
			wantErr: ErrInvalidAddress,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.message.Validate()
			require.Error(t, err)
			assert.ErrorIs(t, err, tt.wantErr)
		})
	}
}

func TestSendBuildsExpectedHeaders(t *testing.T) {
	dialer := &mockDialer{}
	cl := newTestClient(dialer)

	msg := NewMessage(
		WithSubject("Welcome"),
		WithFrom("Company", "noreply@company.com"),
		WithTo("John", "john@example.com"),
		WithCC("Team", "team@example.com"),
		WithReplyTo("Support", "support@company.com"),
		WithTextBody("plain"),
		WithHTMLBody("<b>html</b>"),
	)

	require.NoError(t, cl.Send(msg))
	require.Len(t, dialer.messages, 1)

	gm := dialer.messages[0]
	assert.Equal(t, []string{"Welcome"}, gm.GetHeader("Subject"))
	assert.Contains(t, gm.GetHeader("From")[0], "noreply@company.com")
	assert.Contains(t, gm.GetHeader("To")[0], "john@example.com")
	assert.Contains(t, gm.GetHeader("Cc")[0], "team@example.com")
	assert.Contains(t, gm.GetHeader("Reply-To")[0], "support@company.com")
}

func TestSendEmailBackwardCompatible(t *testing.T) {
	dialer := &mockDialer{}
	cl := newTestClient(dialer)

	err := cl.SendEmail(
		"Subject",
		"Sender", "sender@example.com",
		"<p>hello</p>",
		"Recipient", "recipient@example.com",
	)
	require.NoError(t, err)
	require.Len(t, dialer.messages, 1)

	gm := dialer.messages[0]
	assert.Equal(t, []string{"Subject"}, gm.GetHeader("Subject"))
	assert.Contains(t, gm.GetHeader("From")[0], "sender@example.com")
	assert.Contains(t, gm.GetHeader("To")[0], "recipient@example.com")
}

func TestSendWrapsDialerError(t *testing.T) {
	dialer := &mockDialer{err: errors.New("smtp unavailable")}
	cl := newTestClient(dialer)

	msg := NewMessage(
		WithSubject("Hello"),
		WithFrom("Sender", "sender@example.com"),
		WithTo("Recipient", "recipient@example.com"),
		WithHTMLBody("<p>hi</p>"),
	)

	err := cl.Send(msg)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "recipient@example.com")
	assert.Contains(t, err.Error(), "smtp unavailable")
}

func TestSecureTLSConfig(t *testing.T) {
	t.Run("defaults", func(t *testing.T) {
		cfg := secureTLSConfig("smtp.example.com", nil)
		assert.Equal(t, "smtp.example.com", cfg.ServerName)
		assert.Equal(t, uint16(tls.VersionTLS12), cfg.MinVersion)
	})

	t.Run("preserves custom values", func(t *testing.T) {
		custom := &tls.Config{
			ServerName:         "custom.example.com",
			MinVersion:         tls.VersionTLS13,
			InsecureSkipVerify: true,
		}

		cfg := secureTLSConfig("smtp.example.com", custom)
		assert.Equal(t, "custom.example.com", cfg.ServerName)
		assert.Equal(t, uint16(tls.VersionTLS13), cfg.MinVersion)
		assert.True(t, cfg.InsecureSkipVerify)
		assert.NotSame(t, custom, cfg)
	})

	t.Run("fills missing server name", func(t *testing.T) {
		custom := &tls.Config{MinVersion: tls.VersionTLS13}
		cfg := secureTLSConfig("smtp.example.com", custom)
		assert.Equal(t, "smtp.example.com", cfg.ServerName)
	})
}
