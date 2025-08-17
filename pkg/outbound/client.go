package outbound

import (
	"context"
	"errors"
	"net/http"
	"time"

	"github.com/sony/gobreaker"
)

type Options struct {
	Timeout      time.Duration
	MaxRetries   int
	RetryBackoff time.Duration
}

type Client struct {
	http *http.Client
	cb   *gobreaker.CircuitBreaker
	opt  Options
}

func New(opt Options) *Client {
	if opt.Timeout <= 0 {
		opt.Timeout = 5 * time.Second
	}
	if opt.RetryBackoff <= 0 {
		opt.RetryBackoff = 200 * time.Millisecond
	}
	st := gobreaker.Settings{Name: "outbound", Timeout: 5 * time.Second}
	return &Client{http: &http.Client{Timeout: opt.Timeout}, cb: gobreaker.NewCircuitBreaker(st), opt: opt}
}

func (c *Client) Do(req *http.Request) (*http.Response, error) {
	var lastErr error
	attempts := c.opt.MaxRetries + 1
	for i := 0; i < attempts; i++ {
		resp, err := c.withBreaker(req)
		if err == nil {
			return resp, nil
		}
		lastErr = err
		if i < attempts-1 {
			time.Sleep(c.opt.RetryBackoff)
		}
	}
	return nil, lastErr
}

func (c *Client) withBreaker(req *http.Request) (*http.Response, error) {
	v, err := c.cb.Execute(func() (interface{}, error) {
		// per-attempt context deadline
		ctx, cancel := context.WithTimeout(req.Context(), c.opt.Timeout)
		defer cancel()
		r := req.Clone(ctx)
		resp, err := c.http.Do(r)
		if err != nil {
			return nil, err
		}
		if resp.StatusCode >= 500 {
			return nil, errors.New("server error")
		}
		return resp, nil
	})
	if err != nil {
		return nil, err
	}
	return v.(*http.Response), nil
}
