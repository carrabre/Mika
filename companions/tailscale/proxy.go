package main

import (
	"net/http"
	"net/http/httputil"
	"net/url"
	"strings"
)

// Headers Mika trusts only from this process. Whatever a caller sends under these names is dropped.
const (
	headerSecret = "X-Mika-Tailscale"
	headerCaller = "X-Mika-Caller"
)

// newProxy forwards every request unchanged to Mika's loopback endpoint, adding the shared secret and
// the real caller address. Responses stream back as they come (no buffering), so SSE works.
func newProxy(upstream, secret string) http.Handler {
	target := &url.URL{Scheme: "http", Host: upstream}
	return &httputil.ReverseProxy{
		Rewrite: func(r *httputil.ProxyRequest) {
			r.SetURL(target)
			r.Out.Host = r.In.Host
			for name := range r.Out.Header {
				if strings.HasPrefix(strings.ToLower(name), "x-mika-tailscale") || strings.EqualFold(name, headerCaller) {
					r.Out.Header.Del(name)
				}
			}
			r.Out.Header.Set(headerSecret, secret)
			if c := caller(r.In); c != "" {
				r.Out.Header.Set(headerCaller, c)
			}
		},
		FlushInterval: -1,
		ErrorHandler: func(w http.ResponseWriter, _ *http.Request, _ error) {
			http.Error(w, "Mika is not answering", http.StatusBadGateway)
		},
	}
}
