package integrations

import "context"

type SMSAdapter interface {
	Send(ctx context.Context, to string, message string, metadata map[string]interface{}) error
}