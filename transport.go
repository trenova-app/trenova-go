package trenova

import (
	"bytes"
	"context"
	"crypto/rand"
	"encoding/hex"

	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"
)

type transport struct {
	client  *http.Client
	base    string
	token   string
	retries int
}

var errConfig = errors.New("trenova: invalid credentials, timeout, retries or origin")
var errPath = errors.New("trenova: invalid path parameter")

func validOrigin(c Config) bool {
	u, err := url.Parse(c.BaseURL)
	if err != nil || u.Hostname() == "" || u.User != nil || u.RawQuery != "" || u.Fragment != "" ||
		(u.Path != "" && u.Path != "/") {
		return false
	}
	local := u.Scheme == "http" &&
		(u.Hostname() == "localhost" || u.Hostname() == "127.0.0.1" || u.Hostname() == "::1")
	return local || u.Scheme == "https"
}

func newTransport(c Config) (*transport, error) {
	if !validOrigin(c) || c.APIKey == "" ||
		strings.ContainsAny(c.APIKey, " \n\r\t") ||
		c.Timeout < 0 ||
		c.Retries > 10 {
		return nil, errConfig
	}
	if c.Timeout == 0 {
		c.Timeout = 30 * time.Second
	}
	if c.Retries == 0 {
		c.Retries = 2
	}
	client := &http.Client{
		Timeout:       c.Timeout,
		CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
	}
	return &transport{
		client:  client,
		base:    strings.TrimSuffix(c.BaseURL, "/"),
		token:   c.APIKey,
		retries: c.Retries,
	}, nil
}

func (t *transport) call(ctx context.Context, op operation, result func(io.Reader) error) error {
	endpoint, err := op.url(t.base)
	if err != nil {
		return err
	}
	var data []byte
	if op.body != nil {
		data, err = op.body()
		if err != nil {
			return fmt.Errorf("trenova: encode body: %w", err)
		}
	}
	var id [16]byte
	if op.keyed && op.key == "" {
		rand.Read(id[:])
		op.key = hex.EncodeToString(id[:])
	}
	for attempt := 0; ; attempt++ {
		resp, sendErr := t.send(ctx, op, endpoint, data)
		if sendErr != nil {
			return fmt.Errorf("trenova: send: %w", sendErr)
		}
		delay, again := retryDelay(resp, attempt, t.client.Timeout)
		if !again || attempt >= t.retries || (op.method != http.MethodGet && !op.keyed) {
			return decode(resp, result)
		}
		if closeErr := resp.Body.Close(); closeErr != nil {
			return fmt.Errorf("trenova: close: %w", closeErr)
		}
		select {
		case <-ctx.Done():
			return fmt.Errorf("trenova: retry: %w", ctx.Err())
		case <-time.After(delay):
		}
	}
}

func (t *transport) send(ctx context.Context, op operation, endpoint string, data []byte) (*http.Response, error) {
	req, requestErr := http.NewRequestWithContext(
		ctx,
		op.method,
		endpoint,
		bytes.NewReader(data),
	)
	if requestErr != nil {
		return nil, fmt.Errorf("trenova: request: %w", requestErr)
	}
	req.Header.Set("Authorization", "Bearer "+t.token)
	req.Header.Set("Accept", "application/json")
	if op.keyed {
		req.Header.Set("Idempotency-Key", op.key)
	}
	if data != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	return t.client.Do(req)
}

func retryDelay(resp *http.Response, attempt int, timeout time.Duration) (time.Duration, bool) {
	switch resp.StatusCode {
	case http.StatusTooManyRequests,
		http.StatusBadGateway,
		http.StatusServiceUnavailable,
		http.StatusGatewayTimeout:
	default:
		return 0, false
	}
	wait := 100 * time.Millisecond << attempt
	if raw := resp.Header.Get("Retry-After"); raw != "" {
		seconds, err := strconv.ParseUint(raw, 10, 32)
		if err != nil {
			return 0, false
		}
		wait = time.Duration(seconds) * time.Second
	}
	return wait, wait <= timeout
}

func decode(resp *http.Response, result func(io.Reader) error) (err error) {
	defer func() { err = errors.Join(err, resp.Body.Close()) }()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		failure := &Error{Status: resp.StatusCode}
		if failure.Problem.decode(resp.Body) != nil {
			failure.Problem = nil
		}
		return failure
	}
	if resp.StatusCode == http.StatusNoContent || result == nil {
		return nil
	}
	if err = result(resp.Body); err != nil {
		return fmt.Errorf("trenova: response: %w", err)
	}
	return nil
}
