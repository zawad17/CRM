package integrations

import "context"

type EmailAdapter interface {
	Send(ctx context.Context, to string, subject string, body string, metadata map[string]interface{}) error
}

// Example minimal SMTP adapter can implement EmailAdapter