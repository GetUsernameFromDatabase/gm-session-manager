package web

import (
	"bytes"
	"compress/gzip"
	"io"
	"net/http"
	"strings"
	"sync"

	"github.com/gin-gonic/gin"

	"gm-session-manager/internal/auth"
)

// Headers and the coding name of HTTP compression.
const (
	headerAcceptEncoding  = "Accept-Encoding"
	headerContentEncoding = "Content-Encoding"
	headerVary            = "Vary"
	encodingGzip          = "gzip"
)

// gzipTypes are the response types worth compressing; images, zips and other
// downloads are compressed already.
var gzipTypes = []string{"text/html", "application/json", "text/plain"}

// gzipPool reuses the writers of [gzipResponses]: each holds several hundred KB of state.
var gzipPool = sync.Pool{New: func() any {
	w, _ := gzip.NewWriterLevel(io.Discard, gzip.BestSpeed) // a valid level never fails
	return w
}}

// gzipBytes compresses b at the best level, for content compressed once and served many times.
func gzipBytes(b []byte) []byte {
	var buf bytes.Buffer
	w, _ := gzip.NewWriterLevel(&buf, gzip.BestCompression) // a valid level never fails
	_, _ = w.Write(b)                                       // a bytes.Buffer never fails
	_ = w.Close()
	return buf.Bytes()
}

// acceptsGzip reports whether the client lists gzip in Accept-Encoding without q=0.
func acceptsGzip(r *http.Request) bool {
	for part := range strings.SplitSeq(r.Header.Get(headerAcceptEncoding), ",") {
		name, params, _ := strings.Cut(part, ";")
		if strings.EqualFold(strings.TrimSpace(name), encodingGzip) {
			q, isQ := strings.CutPrefix(strings.TrimSpace(params), "q=")
			return !isQ || strings.TrimRight(q, "0.") != ""
		}
	}
	return false
}

// gzipResponses compresses pages and JSON for LAN clients that take gzip, at
// the fastest level; assets are compressed once at the best ([App.mountAssets]).
// Loopback clients, the GM's own browser and the player app, get them plain:
// there is no network to save.
func gzipResponses(c *gin.Context) {
	if auth.IsLoopback(c.Request) || !acceptsGzip(c.Request) {
		c.Next()
		return
	}
	w := &gzipWriter{ResponseWriter: c.Writer}
	c.Writer = w
	defer w.close()
	c.Next()
}

// gzipWriter decides at the first write, once the handler has set the type and status.
type gzipWriter struct {
	gin.ResponseWriter
	gz      *gzip.Writer // nil while undecided and when the response goes out plain
	decided bool
}

func (w *gzipWriter) start() {
	if w.decided {
		return
	}
	w.decided = true
	h := w.Header()
	// A range covers the plain bytes; Content-Encoding set means compressed already.
	if w.Status() == http.StatusPartialContent || h.Get(headerContentEncoding) != "" {
		return
	}
	for _, t := range gzipTypes {
		if strings.HasPrefix(h.Get("Content-Type"), t) {
			h.Del("Content-Length")
			h.Del("Accept-Ranges") // a resumed download would get plain bytes at a gzip offset
			h.Set(headerContentEncoding, encodingGzip)
			h.Add(headerVary, headerAcceptEncoding)
			w.gz, _ = gzipPool.Get().(*gzip.Writer)
			w.gz.Reset(w.ResponseWriter)
			return
		}
	}
}

func (w *gzipWriter) Write(b []byte) (int, error) {
	w.start()
	if w.gz == nil {
		return w.ResponseWriter.Write(b)
	}
	return w.gz.Write(b)
}

// WriteString is overridden too: the embedded one would bypass the compressor.
func (w *gzipWriter) WriteString(s string) (int, error) {
	return w.Write([]byte(s))
}

// Flush decides first: it sends the headers, which must carry the decision.
func (w *gzipWriter) Flush() {
	w.start()
	if w.gz != nil {
		_ = w.gz.Flush()
	}
	w.ResponseWriter.Flush()
}

// close writes the gzip trailer and returns the writer to [gzipPool].
func (w *gzipWriter) close() {
	if w.gz == nil {
		return
	}
	_ = w.gz.Close()
	w.gz.Reset(io.Discard) // drop the response so the pool does not keep it alive
	gzipPool.Put(w.gz)
	w.gz = nil // c.Writer outlives the middleware: a late write must not reach another request's writer
}
