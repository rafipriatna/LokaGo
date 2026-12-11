package mail

import (
	"context"
	"fmt"
)

// Message is an email message.
type Message struct {
	To      []string
	Subject string
	Body    string
	HTML    string
}

// Mailer sends mail.
type Mailer interface {
	Send(ctx context.Context, msg Message) error
}

// LogMailer logs messages (useful for dev/testing).
type LogMailer struct {
	Sent []Message
}

func (m *LogMailer) Send(_ context.Context, msg Message) error {
	m.Sent = append(m.Sent, msg)
	fmt.Printf("[mail] to=%v subject=%q\n", msg.To, msg.Subject)
	return nil
}
