package web

import (
	"bytes"
	"crypto/rand"
	"encoding/csv"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"log/slog"
	"net/http"
	"net/url"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"
	"unicode/utf8"

	"github.com/a-h/templ"
	"github.com/gin-gonic/gin"

	"gm-session-manager/internal/db/sqlc"
	"gm-session-manager/internal/route"
	"gm-session-manager/internal/web/core"
	"gm-session-manager/internal/web/views"
)

// Limits for CSV imports held between upload and commit.
const (
	maxImportBytes = 5 << 20
	// maxImportRows keeps one refresh near 16 MB: every change in the review
	// re-renders all kept rows, about 3.3 KB each (BenchmarkImportReview).
	maxImportRows   = 5000
	maxImports      = 7
	importLifetime  = 3 * 24 * time.Hour
	noImportColumn  = -1
	importFileField = "file"
)

// ImportsDir is the folder under DATA_DIR holding unfinished CSV imports, two files each:
// the CSV (<token>.json) and the last review form (<token>.form).
const ImportsDir = "imports"

const (
	importDataExt = ".json"
	importFormExt = ".form"
)

// importTokenRe is the shape of [rand.Text], the only file names load accepts.
var importTokenRe = regexp.MustCompile(`^[A-Z2-7]{26}$`)

// csvImport is an uploaded CSV waiting for the GM to map and pick rows. The
// exported fields are its .json file; form has its own file.
type csvImport struct {
	CampaignID int64      `json:"campaign_id"`
	Source     string     `json:"source"`
	Created    time.Time  `json:"created"`
	Header     []string   `json:"header"`
	Rows       [][]string `json:"rows"`
	Expires    time.Time  `json:"expires"`
	// form is the last review form saved: columns, targets, ticks, filters.
	form url.Values
}

// csvImports holds imports in progress, in memory and in dir, so a restart keeps them.
type csvImports struct {
	mu  sync.Mutex
	m   map[string]csvImport
	dir string
}

// write replaces dir/name whole, through a temp file, so a crash leaves the old or the new one.
func (s *csvImports) write(name string, data []byte) error {
	if err := os.MkdirAll(s.dir, 0o750); err != nil {
		return err
	}
	f, err := os.CreateTemp(s.dir, "*.tmp")
	if err != nil {
		return err
	}
	_, err = f.Write(data)
	if cerr := f.Close(); err == nil {
		err = cerr
	}
	if err == nil {
		err = os.Rename(f.Name(), filepath.Join(s.dir, name))
	}
	if err != nil {
		_ = os.Remove(f.Name())
	}
	return err
}

func (s *csvImports) saveData(token string, imp csvImport) error {
	data, err := json.Marshal(imp)
	if err != nil {
		return err
	}
	return s.write(token+importDataExt, data)
}

// forget removes an import from memory and disk; the caller holds mu.
func (s *csvImports) forget(token string) {
	delete(s.m, token)
	for _, ext := range []string{importDataExt, importFormExt} {
		_ = os.Remove(filepath.Join(s.dir, token+ext))
	}
}

// read loads one import's files; an expired or unreadable one is an error.
func (s *csvImports) read(token string) (csvImport, error) {
	//nolint:gosec // load passes only tokens that match importTokenRe
	data, err := os.ReadFile(filepath.Join(s.dir, token+importDataExt))
	if err != nil {
		return csvImport{}, err
	}
	var imp csvImport
	if err := json.Unmarshal(data, &imp); err != nil {
		return csvImport{}, err
	}
	if !time.Now().Before(imp.Expires) {
		return csvImport{}, errors.New("expired")
	}
	//nolint:gosec // as above
	raw, err := os.ReadFile(filepath.Join(s.dir, token+importFormExt))
	if errors.Is(err, fs.ErrNotExist) {
		return imp, nil
	}
	if err != nil {
		return csvImport{}, err
	}
	if imp.form, err = url.ParseQuery(string(raw)); err != nil {
		return csvImport{}, err
	}
	return imp, nil
}

// load reads the imports left on disk by an earlier run, and deletes the
// expired, unreadable and oddly named files.
func (s *csvImports) load() error {
	s.mu.Lock()
	defer s.mu.Unlock()
	entries, err := os.ReadDir(s.dir)
	if errors.Is(err, fs.ErrNotExist) {
		return nil
	}
	if err != nil {
		return err
	}
	if s.m == nil {
		s.m = map[string]csvImport{}
	}
	tokens := map[string]bool{}
	for _, e := range entries {
		ext := filepath.Ext(e.Name())
		token := strings.TrimSuffix(e.Name(), ext)
		if e.IsDir() || (ext != importDataExt && ext != importFormExt) ||
			!importTokenRe.MatchString(token) {
			_ = os.Remove(filepath.Join(s.dir, e.Name()))
			continue
		}
		tokens[token] = true
	}
	for token := range tokens {
		imp, err := s.read(token)
		if err != nil {
			slog.Warn("drop unfinished import", "token", token, "err", err)
			s.forget(token)
			continue
		}
		s.m[token] = imp
	}
	return nil
}

// put stores a new import under a fresh token.
func (s *csvImports) put(imp csvImport) (string, error) {
	token := rand.Text()
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.m == nil {
		s.m = map[string]csvImport{}
	}
	now := time.Now()
	for k, v := range s.m {
		if now.After(v.Expires) {
			s.forget(k)
		}
	}
	for len(s.m) >= maxImports {
		oldest := ""
		for k, v := range s.m {
			if oldest == "" || v.Expires.Before(s.m[oldest].Expires) {
				oldest = k
			}
		}
		s.forget(oldest)
	}
	imp.Created = now
	imp.Expires = now.Add(importLifetime)
	s.m[token] = imp
	if err := s.saveData(token, imp); err != nil {
		s.forget(token)
		return "", err
	}
	return token, nil
}

// list is the campaign's live imports, newest first.
func (s *csvImports) list(campaignID int64) []views.ImportPending {
	s.mu.Lock()
	defer s.mu.Unlock()
	var out []views.ImportPending
	now := time.Now()
	for token, imp := range s.m {
		if imp.CampaignID == campaignID && now.Before(imp.Expires) {
			out = append(out, views.ImportPending{
				Token: token, Source: imp.Source, Rows: len(imp.Rows), Created: imp.Created,
			})
		}
	}
	slices.SortFunc(out, func(a, b views.ImportPending) int { return b.Created.Compare(a.Created) })
	return out
}

// setForm keeps the last review form of an import.
func (s *csvImports) setForm(token string, campaignID int64, form url.Values) (bool, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	imp, ok := s.m[token]
	if !ok || imp.CampaignID != campaignID || !time.Now().Before(imp.Expires) {
		return false, nil
	}
	// Disk first: a failed write must not leave memory ahead of what a restart loads.
	if err := s.write(token+importFormExt, []byte(form.Encode())); err != nil {
		return false, err
	}
	imp.form = form
	s.m[token] = imp
	return true, nil
}

func (s *csvImports) get(token string, campaignID int64) (csvImport, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	imp, ok := s.m[token]
	return imp, ok && imp.CampaignID == campaignID && time.Now().Before(imp.Expires)
}

// setCell edits one cell and returns the updated import. Copy-on-write: a
// request still holding the old [csvImport] keeps reading the old rows.
func (s *csvImports) setCell(
	token string,
	campaignID int64,
	row, col int,
	value string,
) (csvImport, bool, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	imp, ok := s.m[token]
	if !ok || imp.CampaignID != campaignID || !time.Now().Before(imp.Expires) ||
		row < 0 || row >= len(imp.Rows) || col < 0 || col >= len(imp.Rows[row]) {
		return csvImport{}, false, nil
	}
	imp.Rows = slices.Clone(imp.Rows)
	imp.Rows[row] = slices.Clone(imp.Rows[row])
	imp.Rows[row][col] = strings.TrimSpace(value)
	// Disk first, as in setForm.
	if err := s.saveData(token, imp); err != nil {
		return csvImport{}, false, err
	}
	s.m[token] = imp
	return imp, true, nil
}

func (s *csvImports) drop(token string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.forget(token)
}

// parseCSV reads a CSV whose first row is the header. Short rows are
// padded and blank rows dropped.
func parseCSV(r io.Reader) ([]string, [][]string, error) {
	raw, err := io.ReadAll(io.LimitReader(r, maxImportBytes+1))
	if err != nil {
		return nil, nil, err
	}
	if len(raw) > maxImportBytes {
		return nil, nil, errors.New("the CSV is larger than 5 MB")
	}
	cr := csv.NewReader(bytes.NewReader(bytes.TrimPrefix(raw, []byte("\xef\xbb\xbf"))))
	cr.FieldsPerRecord = -1
	cr.LazyQuotes = true
	records, err := cr.ReadAll()
	if err != nil {
		return nil, nil, err
	}
	if len(records) < 2 {
		return nil, nil, fmt.Errorf("the file needs a header row and at least one row")
	}
	header := records[0]
	var rows [][]string
	for _, rec := range records[1:] {
		if strings.TrimSpace(strings.Join(rec, "")) == "" {
			continue
		}
		for len(rec) < len(header) {
			rec = append(rec, "")
		}
		rows = append(rows, rec)
	}
	if len(rows) > maxImportRows {
		return nil, nil, fmt.Errorf("the file has more than %d rows", maxImportRows)
	}
	return header, rows, nil
}

// Header words that suggest each image field.
var (
	nameHints        = []string{"name", "title"}
	linkHints        = []string{"link", "url", "image", "img", "src", "href", "picture", "photo"}
	categoryHints    = []string{"category", "type", "kind", "group", "tag"}
	descriptionHints = []string{"description", "desc", "notes", "details", "about", "summary"}
)

// guessSample bounds how many rows [guessMapping] looks at.
const guessSample = 200

// The [imageForm] tags' limits, so an imported image can be edited later.
const (
	maxNameLen        = 200
	maxLinkLen        = 2000
	maxCategoryLen    = 100
	maxDescriptionLen = 10000
)

// tooLong reports whether s has more characters than validate's max=n allows.
func tooLong(s string, n int) bool { return utf8.RuneCountInString(s) > n }

// guessMapping picks the closest column for each field, never one column
// twice: the link is the column most full of http(s) links, the others go
// by header names. It is only the starting point the GM can change.
func guessMapping(header []string, rows [][]string) views.ImportMapping {
	sample := rows[:min(len(rows), guessSample)]
	used := map[int]bool{}
	best := func(score func(col int) float64) int {
		pick, top := noImportColumn, 0.0
		for i := range header {
			if s := score(i); !used[i] && s > top {
				pick, top = i, s
			}
		}
		if pick != noImportColumn {
			used[pick] = true
		}
		return pick
	}
	firstFree := func() int {
		return best(func(int) float64 { return 1 })
	}
	m := views.ImportMapping{}
	m.Link = best(
		func(i int) float64 { return 2*share(sample, i, isHTTPLink) + headerScore(header[i], linkHints) },
	)
	m.Name = best(func(i int) float64 {
		return 2*headerScore(
			header[i],
			nameHints,
		) + share(
			sample,
			i,
			func(s string) bool { return s != "" && !isHTTPLink(s) },
		)
	})
	m.Category = best(func(i int) float64 { return headerScore(header[i], categoryHints) })
	m.Description = best(func(i int) float64 { return headerScore(header[i], descriptionHints) })
	// Name and link are required, so they always get some column.
	if m.Link == noImportColumn {
		m.Link = firstFree()
	}
	if m.Name == noImportColumn {
		m.Name = firstFree()
	}
	return m
}

// headerScore is 1 for a header that is one of hints, 0.5 for one that
// contains a hint ("Image Link"), else 0.
func headerScore(header string, hints []string) float64 {
	h := strings.ToLower(strings.TrimSpace(header))
	if slices.Contains(hints, h) {
		return 1
	}
	if slices.ContainsFunc(hints, func(hint string) bool { return strings.Contains(h, hint) }) {
		return 0.5
	}
	return 0
}

// share is the fraction of rows whose value in col satisfies ok.
func share(rows [][]string, col int, ok func(string) bool) float64 {
	if len(rows) == 0 {
		return 0
	}
	n := 0
	for _, row := range rows {
		if ok(cell(row, col)) {
			n++
		}
	}
	return float64(n) / float64(len(rows))
}

// httpHost is the host of an absolute http(s) link, or "" for anything else.
func httpHost(s string) string {
	u, err := url.Parse(s)
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") {
		return ""
	}
	return u.Host
}

func isHTTPLink(s string) bool { return httpHost(s) != "" }

// cell is row's value in column col, or "" for no column.
func cell(row []string, col int) string {
	if col < 0 || col >= len(row) {
		return ""
	}
	return strings.TrimSpace(row[col])
}

// categoryKey says which spellings start out as one category: those that
// differ only in case and spacing. The GM can still split or merge any.
func categoryKey(s string) string { return strings.ToLower(strings.Join(strings.Fields(s), " ")) }

// reviewRows maps each CSV row through m, marking rows that cannot be imported.
func reviewRows(rows [][]string, m views.ImportMapping) []views.ImportRow {
	out := make([]views.ImportRow, 0, len(rows))
	for i, row := range rows {
		r := views.ImportRow{
			Index:       i,
			Name:        cell(row, m.Name),
			Link:        cell(row, m.Link),
			Category:    cell(row, m.Category),
			Description: cell(row, m.Description),
		}
		r.Host = httpHost(r.Link)
		switch {
		case r.Name == "":
			r.Problem = "no name"
		case tooLong(r.Name, maxNameLen):
			r.Problem = "name too long"
		case r.Host == "":
			r.Problem = "not an http(s) link"
		case tooLong(r.Link, maxLinkLen):
			r.Problem = "link too long"
		case tooLong(r.Description, maxDescriptionLen):
			r.Problem = "description too long"
		}
		out = append(out, r)
	}
	return out
}

// importCategories lists each distinct category value of rows on its own,
// so nothing is merged unless the GM gives two values the same target.
// A value's default target is an existing category with the same
// [categoryKey], else the normalized (lowercase) [categoryKey] itself.
func importCategories(
	rows []views.ImportRow,
	existing []sqlc.ImageCategory,
) []views.ImportCategory {
	counts := map[string]int{}
	defaults := map[string]string{}
	for _, r := range rows {
		if r.Category != "" {
			counts[r.Category]++
			defaults[categoryKey(r.Category)] = categoryKey(r.Category)
		}
	}
	// An existing category wins, so the import never adds a near-duplicate.
	for _, c := range existing {
		defaults[categoryKey(c.Name)] = c.Name
	}
	cats := make([]views.ImportCategory, 0, len(counts))
	for s, n := range counts {
		cats = append(
			cats,
			views.ImportCategory{Source: s, Count: n, Target: defaults[categoryKey(s)]},
		)
	}
	// Sorted by key so the spellings of one category sit together.
	slices.SortFunc(cats, func(a, b views.ImportCategory) int {
		if c := strings.Compare(categoryKey(a.Source), categoryKey(b.Source)); c != 0 {
			return c
		}
		return strings.Compare(a.Source, b.Source)
	})
	return cats
}

// Limits of the column overview and the keep filter.
const (
	overviewSamples = 3
	maxKeepValues   = 100
)

// columnOverview describes each CSV column: distinct values and a few samples.
func columnOverview(header []string, rows [][]string) []views.ImportColumn {
	cols := make([]views.ImportColumn, len(header))
	for i, h := range header {
		seen := map[string]bool{}
		col := views.ImportColumn{Header: h}
		for _, row := range rows {
			v := cell(row, i)
			if seen[v] {
				continue
			}
			seen[v] = true
			if v != "" && len(col.Samples) < overviewSamples {
				col.Samples = append(col.Samples, v)
			}
		}
		col.Distinct = len(seen)
		cols[i] = col
	}
	return cols
}

// keepValues lists the distinct values of column col with their row counts,
// spellings of one value side by side, marking the kept ones. A column with
// too many values to tick through returns none and true.
func keepValues(rows [][]string, col int, kept map[string]bool) ([]views.ImportValue, bool) {
	counts := map[string]int{}
	for _, row := range rows {
		counts[cell(row, col)]++
	}
	if len(counts) > maxKeepValues {
		return nil, true
	}
	vals := make([]views.ImportValue, 0, len(counts))
	for v, n := range counts {
		vals = append(vals, views.ImportValue{Value: v, Count: n, Kept: kept[v]})
	}
	slices.SortFunc(vals, func(a, b views.ImportValue) int {
		if c := strings.Compare(categoryKey(a.Value), categoryKey(b.Value)); c != 0 {
			return c
		}
		return strings.Compare(a.Value, b.Value)
	})
	return vals, false
}

// reviewForm is the review form the request carries (it has the rows field),
// else the one saved with the import; the bool says the request carried it.
func reviewForm(c *gin.Context, imp csvImport) (url.Values, bool) {
	if err := c.Request.ParseForm(); err == nil {
		if _, ok := c.Request.Form[views.ImportRowsField]; ok {
			return c.Request.Form, true
		}
	}
	return imp.form, false
}

// parseRowSet reads the ticked rows of n as app.js sends them: runs and
// single rows ("0-78,80,82"), or after "!" the rows that are not ticked
// (what app.js sends, so rows it never saw count as ticked). Runs may span
// rows that cannot be imported.
func parseRowSet(s string, n int) []bool {
	set := make([]bool, n)
	invert := strings.HasPrefix(s, "!")
	for part := range strings.SplitSeq(strings.TrimPrefix(s, "!"), ",") {
		from, till, isRange := strings.Cut(part, "-")
		if !isRange {
			till = from
		}
		a, errA := strconv.Atoi(from)
		b, errB := strconv.Atoi(till)
		if errA != nil || errB != nil || a < 0 || a > b {
			continue
		}
		for i := a; i <= min(b, n-1); i++ {
			set[i] = true
		}
	}
	if invert {
		for i := range set {
			set[i] = !set[i]
		}
	}
	return set
}

// buildReview applies the review form so far (columns, category targets,
// ticked rows and the row filter) to the CSV. A first visit has no form:
// the guessed columns, the default targets and every importable row.
func buildReview(form url.Values, imp csvImport, v *views.ImportView) {
	v.Header = imp.Header
	v.Map = guessMapping(imp.Header, imp.Rows)
	read := func(dst *int, name string) {
		vs := form[name]
		if len(vs) == 0 {
			return
		}
		if n, err := strconv.Atoi(vs[0]); err == nil && n >= noImportColumn && n < len(imp.Header) {
			*dst = n
		}
	}
	read(&v.Map.Name, views.ImportColName)
	read(&v.Map.Link, views.ImportColLink)
	read(&v.Map.Category, views.ImportColCategory)
	read(&v.Map.Description, views.ImportColDescription)

	// Keep only rows whose filter column holds one of the ticked values (all
	// rows while none is ticked). Rows keep their CSV index.
	v.Total, v.KeepCol = len(imp.Rows), noImportColumn
	read(&v.KeepCol, views.ImportKeepCol)
	v.Columns = columnOverview(imp.Header, imp.Rows)
	kept := map[string]bool{}
	if v.KeepCol != noImportColumn {
		for _, val := range form[views.ImportKeepVal] {
			if s, ok := strings.CutPrefix(val, views.ImportKeepPrefix); ok {
				kept[s] = true
			}
		}
		v.KeepValues, v.TooManyValues = keepValues(imp.Rows, v.KeepCol, kept)
	}
	v.Rows = slices.DeleteFunc(reviewRows(imp.Rows, v.Map), func(r views.ImportRow) bool {
		return len(kept) > 0 && !v.TooManyValues && !kept[cell(imp.Rows[r.Index], v.KeepCol)]
	})
	v.Cats = importCategories(v.Rows, v.Categories)
	sources, targets := form[views.ImportCatSource], form[views.ImportCatTarget]
	chosen := map[string]string{}
	for i := range min(len(sources), len(targets)) {
		chosen[sources[i]] = strings.TrimSpace(targets[i])
	}
	target := map[string]string{}
	for i, cat := range v.Cats {
		if t, ok := chosen[cat.Source]; ok {
			v.Cats[i].Target = t
		}
		target[cat.Source] = v.Cats[i].Target
	}

	// Once the form has been seen, only the rows it ticks stay ticked.
	encoded, reviewed := form[views.ImportRowsField]
	var picked []bool
	if reviewed {
		picked = parseRowSet(encoded[0], len(imp.Rows))
	}
	for i := range v.Rows {
		r := &v.Rows[i]
		r.Target = target[r.Category]
		if r.Problem == "" && tooLong(r.Target, maxCategoryLen) {
			r.Problem = "category too long"
		}
		r.Ticked = r.Problem == "" && (!reviewed || picked[r.Index])
	}
	if q := form[views.ImportFilterQ]; len(q) > 0 {
		v.FilterQ = q[0]
	}
	if f := form[views.ImportFilterCategory]; len(f) > 0 {
		v.FilterCategory = f[0]
	}
	if f := form[views.ImportFilterStatus]; len(f) > 0 {
		v.FilterStatus = f[0]
	}
}

func (a *App) importUploadPage(c *gin.Context) {
	id, ok := a.IDParam(c, "campaign")
	if !ok {
		return
	}
	w, camp, ok := a.CampaignAccess(c, id)
	if !ok {
		return
	}
	a.Render(
		c,
		http.StatusOK,
		views.ImportUploadPage(
			a.Layout(w, "Import images", views.NavImages, &camp, false),
			id,
			a.imports.list(id),
		),
	)
}

func (a *App) importUpload(c *gin.Context) {
	id, ok := a.IDParam(c, "campaign")
	if !ok {
		return
	}
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, maxImportBytes+1<<20)
	f, source, err := csvSource(c)
	if err != nil {
		a.Fail(c, http.StatusUnprocessableEntity, err.Error())
		return
	}
	defer func() { _ = f.Close() }()
	header, rows, err := parseCSV(f)
	if err != nil {
		a.Fail(c, http.StatusUnprocessableEntity, "Could not read the CSV: "+err.Error())
		return
	}
	token, err := a.imports.put(
		csvImport{CampaignID: id, Source: source, Header: header, Rows: rows},
	)
	if err != nil {
		slog.Error("save import", "err", err)
		a.Fail(c, http.StatusInternalServerError, "Could not keep the import: "+err.Error())
		return
	}
	c.Redirect(http.StatusSeeOther, route.Path(route.CampaignImagesImportReview, id, token))
}

// csvImportForm is the CSV link, used when no file is uploaded.
type csvImportForm struct {
	URL string `form:"url" validate:"required,http_url,max=2000"`
}

// csvTimeout keeps a dead CSV link from hanging the request.
const csvTimeout = 20 * time.Second

// csvClient fetches CSV links.
var csvClient = &http.Client{Timeout: csvTimeout}

// csvSource opens the uploaded CSV file, or else downloads the CSV link;
// the name says where it came from (file name, or host and last path segment).
func csvSource(c *gin.Context) (io.ReadCloser, string, error) {
	if fh, err := c.FormFile(importFileField); err == nil {
		if fh.Size > maxImportBytes {
			return nil, "", errors.New("the CSV is larger than 5 MB")
		}
		f, err := fh.Open()
		return f, fh.Filename, err
	}
	var form csvImportForm
	if err := c.ShouldBind(&form); err != nil {
		return nil, "", errors.New("choose a CSV file or give an http(s) link to one")
	}
	req, err := http.NewRequestWithContext(
		c.Request.Context(),
		http.MethodGet,
		strings.TrimSpace(form.URL),
		nil,
	)
	if err != nil {
		return nil, "", errors.New("that link is not valid")
	}
	res, err := csvClient.Do(req)
	if err != nil {
		return nil, "", fmt.Errorf("could not download the CSV: %w", err)
	}
	if res.StatusCode != http.StatusOK {
		_ = res.Body.Close()
		return nil, "", fmt.Errorf("could not download the CSV: %s", res.Status)
	}
	return res.Body, path.Join(req.URL.Host, path.Base(req.URL.Path)), nil
}

// importParam loads the import in progress for :campaign and :token.
func (a *App) importParam(c *gin.Context) (int64, string, csvImport, bool) {
	id, ok := a.IDParam(c, "campaign")
	if !ok {
		return 0, "", csvImport{}, false
	}
	token := c.Param("token")
	imp, ok := a.imports.get(token, id)
	if !ok {
		a.FailBack(
			c,
			http.StatusNotFound,
			"This import has expired. Upload the file again.",
			route.Path(route.CampaignImagesImport, id),
			"Start the import again",
		)
	}
	return id, token, imp, ok
}

func (a *App) importReviewPage(c *gin.Context) error {
	id, token, imp, ok := a.importParam(c)
	if !ok {
		return nil
	}
	w, camp, ok := a.CampaignAccess(c, id)
	if !ok {
		return nil
	}
	cats, err := a.Store.ListImageCategories(c.Request.Context(), id)
	if err != nil {
		return err
	}
	v := views.ImportView{CampaignID: id, Token: token, Categories: cats}
	form, carried := reviewForm(c, imp)
	buildReview(form, imp, &v)
	// Opening or resuming the page carries no form: nothing new to save.
	// A failed save still renders, with a warning: the GM keeps working, and the next save retries.
	var warn templ.Component = templ.NopComponent
	if carried {
		if _, err := a.imports.setForm(token, id, form); err != nil {
			slog.Error("save import form", "err", err)
			warn = views.Toast(views.ImportNotSaved, true)
		}
	}
	if core.IsHTMX(c) {
		// A category edit changes only the category list and the filter bar's choices;
		// app.js relabels the rows itself.
		if c.GetHeader(headerHXTarget) == views.ImportCategoriesID {
			a.Render(c, http.StatusOK, templ.Join(views.ImportCategoriesPart(v), warn))
			return nil
		}
		a.Render(c, http.StatusOK, templ.Join(views.ImportReview(v), warn))
		return nil
	}
	a.Render(
		c,
		http.StatusOK,
		views.ImportReviewPage(a.Layout(w, "Import images", views.NavImages, &camp, false), v),
	)
	return nil
}

// importLinkForm is one row's edited link; max matches [maxLinkLen].
type importLinkForm struct {
	Row  int    `form:"row"  validate:"min=0"`
	Link string `form:"link" validate:"max=2000"`
}

// importLink edits one row's link in the held CSV and answers with that row
// alone (nothing when the keep filter no longer shows it).
func (a *App) importLink(c *gin.Context) error {
	id, token, imp, ok := a.importParam(c)
	if !ok {
		return nil
	}
	var f importLinkForm
	if !a.BindForm(c, &f) {
		return nil
	}
	cats, err := a.Store.ListImageCategories(c.Request.Context(), id)
	if err != nil {
		return err
	}
	v := views.ImportView{CampaignID: id, Token: token, Categories: cats}
	// The posted form says which column holds the link.
	form, _ := reviewForm(c, imp)
	buildReview(form, imp, &v)
	if f.Row >= len(imp.Rows) || v.Map.Link == noImportColumn {
		return core.NewUserError(errors.New("that row or link column does not exist"))
	}
	imp, ok, err = a.imports.setCell(token, id, f.Row, v.Map.Link, f.Link)
	if err != nil {
		return err
	}
	if !ok {
		return core.NewUserError(errors.New("this import has expired"))
	}
	v = views.ImportView{CampaignID: id, Token: token, Categories: cats}
	buildReview(form, imp, &v)
	for _, r := range v.Rows {
		if r.Index == f.Row {
			// An edited link is one the GM wants, whatever the tick was.
			r.Ticked = r.Problem == ""
			a.Render(c, http.StatusOK, views.ImportRowItem(r))
			return nil
		}
	}
	// An empty 200 swaps the row away.
	c.Status(http.StatusOK)
	return nil
}

// importState saves the review form as it stands (ticks included), which app.js
// posts shortly after the last tick change.
func (a *App) importState(c *gin.Context) error {
	id, token, imp, ok := a.importParam(c)
	if !ok {
		return nil
	}
	form, carried := reviewForm(c, imp)
	if !carried {
		return core.NewUserError(errors.New("the review form is missing"))
	}
	saved, err := a.imports.setForm(token, id, form)
	if err != nil {
		return err
	}
	// It may have expired since importParam.
	if !saved {
		return core.NewUserError(errors.New("this import has expired"))
	}
	c.Status(http.StatusNoContent)
	return nil
}

// importDiscard drops an unfinished import and goes back to the upload page.
func (a *App) importDiscard(c *gin.Context) error {
	id, token, _, ok := a.importParam(c)
	if !ok {
		return nil
	}
	a.imports.drop(token)
	core.Redirect(c, route.Path(route.CampaignImagesImport, id))
	return nil
}

// importCommit creates the ticked rows, each in the category its value
// was mapped to (none for an empty target).
func (a *App) importCommit(c *gin.Context) error {
	id, token, imp, ok := a.importParam(c)
	if !ok {
		return nil
	}
	ctx := c.Request.Context()
	// The campaign may have been deleted since the upload: a 404, not a foreign key 500.
	if _, err := a.Store.GetCampaign(ctx, id); err != nil {
		return err
	}
	cats, err := a.Store.ListImageCategories(ctx, id)
	if err != nil {
		return err
	}
	v := views.ImportView{Categories: cats}
	form, _ := reviewForm(c, imp)
	buildReview(form, imp, &v)
	n := 0
	err = a.Store.InTx(ctx, func(q *sqlc.Queries) error {
		for _, r := range v.Rows {
			if !r.Ticked {
				continue
			}
			category, err := ensureCategory(ctx, q, id, r.Target)
			if err != nil {
				return err
			}
			if _, err := q.CreateImage(ctx, sqlc.CreateImageParams{
				CampaignID:  id,
				Name:        r.Name,
				Url:         nullString(r.Link),
				CategoryID:  category,
				Description: r.Description,
			}); err != nil {
				return err
			}
			n++
		}
		return nil
	})
	if err != nil {
		return err
	}
	a.imports.drop(token)
	c.Redirect(
		http.StatusSeeOther,
		fmt.Sprintf("%s?imported=%d", route.Path(route.CampaignImages, id), n),
	)
	return nil
}
