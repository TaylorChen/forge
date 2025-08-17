package httpx

import (
	"encoding/json"
	"net/http"
	"strings"
)

// HandlerFunc abstracts request handler.
type HandlerFunc func(*Context)

// Context provides minimal methods used by scaffolded code.
type Context struct {
	w      http.ResponseWriter
	r      *http.Request
	params map[string]string
}

func (c *Context) JSON(code int, v interface{}) {
	c.w.Header().Set("Content-Type", "application/json; charset=utf-8")
	c.w.WriteHeader(code)
	_ = json.NewEncoder(c.w).Encode(v)
}

func (c *Context) ShouldBindJSON(obj interface{}) error { return json.NewDecoder(c.r.Body).Decode(obj) }
func (c *Context) Param(name string) string             { return c.params[name] }
func (c *Context) ResponseWriter() http.ResponseWriter  { return c.w }
func (c *Context) Request() *http.Request               { return c.r }

// Router abstracts basic HTTP routing operations.
type Router interface {
	Group(relativePath string, handlers ...HandlerFunc) Router
	Use(handlers ...HandlerFunc)
	GET(relativePath string, handlers ...HandlerFunc)
	POST(relativePath string, handlers ...HandlerFunc)
	PUT(relativePath string, handlers ...HandlerFunc)
	DELETE(relativePath string, handlers ...HandlerFunc)
}

type route struct {
	method  string
	pattern string
	chain   []HandlerFunc
}

type nativeDispatcher struct{ routes []route }

func (d *nativeDispatcher) add(method, pattern string, chain []HandlerFunc) {
	d.routes = append(d.routes, route{method: method, pattern: normalizePath(pattern), chain: chain})
}

func (d *nativeDispatcher) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	method := r.Method
	if method == http.MethodHead {
		method = http.MethodGet
	}
	for _, rt := range d.routes {
		if rt.method != method {
			continue
		}
		if ok, params := matchPattern(rt.pattern, r.URL.Path); ok {
			ctx := &Context{w: w, r: r, params: params}
			for _, h := range rt.chain {
				h(ctx)
			}
			return
		}
	}
	w.WriteHeader(http.StatusNotFound)
}

type nativeRouter struct {
	d    *nativeDispatcher
	base string
	mws  []HandlerFunc
}

func newNativeRouter(d *nativeDispatcher) Router { return &nativeRouter{d: d} }

func (n *nativeRouter) Group(p string, handlers ...HandlerFunc) Router {
	base := joinPath(n.base, p)
	return &nativeRouter{d: n.d, base: base, mws: append(append([]HandlerFunc{}, n.mws...), handlers...)}
}

func (n *nativeRouter) Use(handlers ...HandlerFunc) { n.mws = append(n.mws, handlers...) }

func (n *nativeRouter) handle(method, p string, handlers ...HandlerFunc) {
	full := joinPath(n.base, p)
	chain := append(append([]HandlerFunc{}, n.mws...), handlers...)
	n.d.add(method, full, chain)
}

func (n *nativeRouter) GET(p string, h ...HandlerFunc)    { n.handle(http.MethodGet, p, h...) }
func (n *nativeRouter) POST(p string, h ...HandlerFunc)   { n.handle(http.MethodPost, p, h...) }
func (n *nativeRouter) PUT(p string, h ...HandlerFunc)    { n.handle(http.MethodPut, p, h...) }
func (n *nativeRouter) DELETE(p string, h ...HandlerFunc) { n.handle(http.MethodDelete, p, h...) }

func normalizePath(p string) string { return "/" + strings.Trim(strings.ReplaceAll(p, "//", "/"), "/") }

func joinPath(base, p string) string {
	if base == "" {
		return normalizePath(p)
	}
	return normalizePath(base + "/" + strings.TrimPrefix(p, "/"))
}

// matchPattern matches "/a/:id" to "/a/1"; returns params map if matched
func matchPattern(pattern, actual string) (bool, map[string]string) {
	p := strings.Split(strings.Trim(normalizePath(pattern), "/"), "/")
	a := strings.Split(strings.Trim(normalizePath(actual), "/"), "/")
	if len(p) != len(a) {
		return false, nil
	}
	params := map[string]string{}
	for i := range p {
		if strings.HasPrefix(p[i], ":") {
			params[p[i][1:]] = a[i]
			continue
		}
		if p[i] != a[i] {
			return false, nil
		}
	}
	return true, params
}
