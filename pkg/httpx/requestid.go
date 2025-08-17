package httpx

import (
	"crypto/rand"
	"encoding/hex"
)

const requestIDHeader = "X-Request-ID"

// RequestID middleware ensures every request has an ID; it propagates incoming or generates a new one.
func RequestID() HandlerFunc {
	return func(c *Context) {
		rid := c.Request().Header.Get(requestIDHeader)
		if rid == "" {
			rid = randomID()
		}
		c.w.Header().Set(requestIDHeader, rid)
	}
}

func randomID() string {
	var b [12]byte
	_, _ = rand.Read(b[:])
	return hex.EncodeToString(b[:])
}

// AccessLog logs basic request info. Real logging is handled by upstream app logger.
func AccessLog() HandlerFunc {
	return func(c *Context) {
		if c.w.Header().Get(requestIDHeader) == "" {
			c.w.Header().Set(requestIDHeader, randomID())
		}
	}
}
