package web

import (
	"bytes"
	"compress/gzip"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
)

func TestAcceptsGzip(t *testing.T) {
	t.Parallel()
	for header, want := range map[string]bool{
		"":                          false,
		"gzip":                      true,
		"gzip, deflate, br, zstd":   true,
		"br;q=1.0, GZIP;q=0.5":      true,
		"deflate":                   false,
		"gzip;q=0":                  false,
		"gzip; q=0.000":             false,
		"gzip;q=0.01":               true,
		"x-gzip":                    false,
		"identity, gzip;q=0, *;q=1": false,
	} {
		req := httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/", nil)
		req.Header.Set(headerAcceptEncoding, header)
		if got := acceptsGzip(req); got != want {
			t.Errorf("%q: %v, want %v", header, got, want)
		}
	}
}

// gunzipped returns the response body, decompressed when it says it is gzipped.
func gunzipped(t *testing.T, w *httptest.ResponseRecorder) string {
	t.Helper()
	if w.Header().Get(headerContentEncoding) != encodingGzip {
		return w.Body.String()
	}
	r, err := gzip.NewReader(w.Body)
	if err != nil {
		t.Fatal(err)
	}
	b, err := io.ReadAll(r)
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

// TestGzipResponses: pages and JSON go out gzipped to LAN clients that take
// it; downloads, ranges, loopback clients and others go out plain.
func TestGzipResponses(t *testing.T) {
	t.Parallel()
	body := strings.Repeat("<p>A goblin appears.</p>", 100)
	r := gin.New()
	r.Use(gzipResponses)
	r.GET(
		"/html",
		func(c *gin.Context) { c.Data(http.StatusOK, "text/html; charset=utf-8", []byte(body)) },
	)
	r.GET("/json", func(c *gin.Context) { c.JSON(http.StatusOK, gin.H{"text": body}) })
	r.GET("/string", func(c *gin.Context) { c.String(http.StatusNotFound, body) })
	r.GET("/zip", func(c *gin.Context) { c.Data(http.StatusOK, "application/zip", []byte(body)) })
	r.GET("/range", func(c *gin.Context) {
		c.Header("Content-Type", "text/plain")
		http.ServeContent(c.Writer, c.Request, "", time.Time{}, strings.NewReader(body))
	})
	for _, tc := range []struct {
		name, path, remote, accept, rangeHeader string
		gzipped                                 bool
	}{
		{name: "page", path: "/html", remote: lanAddr, accept: "gzip, br", gzipped: true},
		{name: "json", path: "/json", remote: lanAddr, accept: "gzip", gzipped: true},
		{name: "error text", path: "/string", remote: lanAddr, accept: "gzip", gzipped: true},
		{name: "loopback", path: "/html", remote: "127.0.0.1:50000", accept: "gzip"},
		{name: "no gzip", path: "/html", remote: lanAddr, accept: "br"},
		{name: "zip", path: "/zip", remote: lanAddr, accept: "gzip"},
		{name: "range", path: "/range", remote: lanAddr, accept: "gzip", rangeHeader: "bytes=0-9"},
	} {
		req := httptest.NewRequestWithContext(t.Context(), http.MethodGet, tc.path, nil)
		req.RemoteAddr = tc.remote
		req.Header.Set(headerAcceptEncoding, tc.accept)
		if tc.rangeHeader != "" {
			req.Header.Set("Range", tc.rangeHeader)
		}
		w := httptest.NewRecorder()
		r.ServeHTTP(w, req)
		got := w.Header().Get(headerContentEncoding) == encodingGzip
		if got != tc.gzipped {
			t.Errorf("%s: gzipped %v, want %v", tc.name, got, tc.gzipped)
		}
		if tc.gzipped && (w.Header().Get("Content-Length") != "" ||
			w.Header().Get(headerVary) != headerAcceptEncoding) {
			t.Errorf("%s: headers %v", tc.name, w.Header())
		}
		if text := gunzipped(t, w); !strings.Contains(text, "goblin") &&
			tc.rangeHeader == "" {
			t.Errorf("%s: body %.40q", tc.name, text)
		}
	}
}

// TestAssetsGzipped: assets come from the copies gzipped at start-up, with an
// ETag of their own that revalidates.
func TestAssetsGzipped(t *testing.T) {
	t.Parallel()
	e := newTestEnv(t)
	get := func(path, accept, ifNoneMatch string) *httptest.ResponseRecorder {
		t.Helper()
		req := httptest.NewRequestWithContext(t.Context(), http.MethodGet, path, nil)
		req.RemoteAddr = lanAddr
		req.Header.Set(headerAcceptEncoding, accept)
		if ifNoneMatch != "" {
			req.Header.Set("If-None-Match", ifNoneMatch)
		}
		w := httptest.NewRecorder()
		e.router.ServeHTTP(w, req)
		return w
	}
	for _, path := range []string{"/assets/js/app.js", "/assets/css/output.css", "/assets/js/shared.js"} {
		plain := get(path, "", "")
		w := get(path, "gzip", "")
		etag := w.Header().Get("ETag")
		if w.Code != http.StatusOK || w.Header().Get(headerContentEncoding) != encodingGzip ||
			!strings.HasSuffix(etag, `-gz"`) ||
			w.Header().Get("Content-Type") != plain.Header().Get("Content-Type") {
			t.Fatalf("%s: %d %v", path, w.Code, w.Header())
		}
		if gunzipped(t, w) != plain.Body.String() {
			t.Errorf("%s: gzipped copy differs", path)
		}
		if w := get(path, "gzip", etag); w.Code != http.StatusNotModified {
			t.Errorf("%s revalidated: %d", path, w.Code)
		}
	}
	if !bytes.Equal([]byte(gunzipped(t, get("/assets/js/shared.js", "gzip", ""))), sharedJS) {
		t.Error("shared.js differs")
	}
}
