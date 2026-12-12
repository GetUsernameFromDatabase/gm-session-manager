package web

import (
	"bytes"
	"context"
	"crypto/sha256"
	"database/sql"
	"embed"
	"fmt"
	"io"
	"io/fs"
	"net"
	"net/http"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/mileusna/useragent"

	"gm-session-manager/internal/enum"
	"gm-session-manager/internal/web/core"
)

//go:embed all:assets
var assetsFS embed.FS

func (a *App) mountAssets(r *gin.Engine) {
	sub, err := fs.Sub(assetsFS, "assets")
	if err != nil {
		panic(err) // the embed pattern guarantees the directory
	}
	etags := assetETags(sub)
	files := http.FileServerFS(sub)
	r.GET("/assets/*path", func(c *gin.Context) {
		p := c.Param("path")
		if strings.HasSuffix(p, "/") {
			c.Status(http.StatusNotFound) // no directory listings
			return
		}
		if p == "/js/shared.js" { // built in Go, not an embedded file
			c.Header("Cache-Control", "no-cache")
			c.Header("ETag", sharedJSETag)
			c.Header("Content-Type", "text/javascript; charset=utf-8")
			http.ServeContent(c.Writer, c.Request, "", time.Time{}, bytes.NewReader(sharedJS))
			return
		}
		if immutableAsset(p) {
			c.Header("Cache-Control", "public, max-age=31536000, immutable")
		} else {
			c.Header("Cache-Control", "no-cache")
			if etag, ok := etags[p]; ok {
				c.Header(
					"ETag",
					etag,
				) // embedded files have no ModTime, so this is the only validator
			}
		}
		c.Request.URL.Path = p
		files.ServeHTTP(c.Writer, c.Request)
	})
}

// versionedPath matches a vendored file under a "name@1.2.3" directory.
var versionedPath = regexp.MustCompile(`^/vendor/.*@\d`)

// immutableAsset: content-hashed and versioned files never change at a URL.
// Unversioned vendor files (htmx.min.js, the tiptap-*.js aliases) do on an
// upgrade, so they revalidate like our own.
func immutableAsset(p string) bool {
	return strings.Contains(p, "/shadcn-templ-") || versionedPath.MatchString(p)
}

// assetETags hashes every revalidated asset once, keyed by its "/path". Files
// are streamed into the hash, so only the short tags stay in memory.
func assetETags(sub fs.FS) map[string]string {
	etags := map[string]string{}
	err := fs.WalkDir(sub, ".", func(p string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() || immutableAsset("/"+p) {
			return err
		}
		f, err := sub.Open(p)
		if err != nil {
			return err
		}
		defer func() { _ = f.Close() }()
		h := sha256.New()
		if _, err := io.Copy(h, f); err != nil {
			return err
		}
		etags["/"+p] = fmt.Sprintf(`"%x"`, h.Sum(nil)[:8])
		return nil
	})
	if err != nil {
		panic(err) // embedded files always read
	}
	return etags
}

// headerHXTarget names the element htmx swaps the response into, as tag#id.
const headerHXTarget = "HX-Target"

// hxTargetID is the id part of the [headerHXTarget] header ("" when the target has none).
func hxTargetID(c *gin.Context) string {
	_, id, _ := strings.Cut(c.GetHeader(headerHXTarget), "#")
	return id
}

// Keys of the JSON answers fetch-based endpoints read.
const (
	keyID         = "id"
	keyName       = "name"
	keyError      = "error"
	keyImage      = "image"
	keyURL        = "url"
	keyMime       = "mime"
	keyDoc        = "doc"
	keyDocVersion = "docVersion"
	keySteps      = "steps"
	keyClientIDs  = "clientIDs"
	keyEditable   = "editable"
	keyVersion    = "version"
)

// linkTarget fills the one target column of note_links and
// entity_field_links that a link of kind uses.
func linkTarget(kind enum.LinkTarget, id int64) (note, entity, image sql.NullInt64) {
	switch kind {
	case enum.LinkNote:
		note = core.NullID(id)
	case enum.LinkEntity:
		entity = core.NullID(id)
	case enum.LinkImage:
		image = core.NullID(id)
	}
	return note, entity, image
}

// userAgentSummary turns a parsed User-Agent into "iOS · Safari".
func userAgentSummary(ua useragent.UserAgent) string {
	device, browser := ua.OS, ua.Name
	switch {
	case device == "" && browser == "":
		return "Unknown device"
	case device == "":
		return browser
	case browser == "":
		return device
	}
	return device + " · " + browser
}

// hostLookupTimeout bounds the reverse lookup of a joining device's name.
const hostLookupTimeout = time.Second

// lanHostname asks the network (usually the router, from DHCP) for the name
// of the device at remoteAddr, "" when nobody knows it.
// shortcut: synchronous, so the waiting page can take up to [hostLookupTimeout]
// when the router does not answer; move to a goroutine and republish if that is noticeable.
func lanHostname(ctx context.Context, remoteAddr string) string {
	ip, _, err := net.SplitHostPort(remoteAddr)
	if err != nil {
		return ""
	}
	ctx, cancel := context.WithTimeout(ctx, hostLookupTimeout)
	defer cancel()
	names, err := net.DefaultResolver.LookupAddr(ctx, ip)
	if err != nil || len(names) == 0 {
		return ""
	}
	return shortHost(names[0])
}

// shortHost keeps a hostname's first label: "miras-pc.lan." is "miras-pc".
func shortHost(name string) string {
	name, _, _ = strings.Cut(strings.TrimSuffix(name, "."), ".")
	return name
}

// formIntQuery reads an optional positive integer query parameter, 0 when
// missing or invalid.
func formIntQuery(c *gin.Context, name string) int64 {
	n, err := strconv.ParseInt(c.Query(name), 10, 64)
	if err != nil || n < 0 {
		return 0
	}
	return n
}
