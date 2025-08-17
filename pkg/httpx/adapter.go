package httpx

import "net/http"

func WrapHTTPHandler(h http.Handler) HandlerFunc {
	return func(c *Context) { h.ServeHTTP(c.ResponseWriter(), c.Request()) }
}

func WrapHTTPHandlerFunc(h http.HandlerFunc) HandlerFunc {
	return func(c *Context) { h(c.ResponseWriter(), c.Request()) }
}
