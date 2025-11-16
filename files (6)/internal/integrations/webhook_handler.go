package integrations

import "context"

type WebhookClient interface {
	Post(ctx context.Context, url string, body []byte, headers map[string]string) (status int, respBody []byte, err error)
}