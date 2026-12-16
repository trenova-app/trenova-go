package trenova

import "time"

type Config struct {
	BaseURL string
	APIKey  string
	Timeout time.Duration
	// Retries defaults to two. Set to a negative number to disable retries.
	Retries int
}
