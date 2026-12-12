package web

import (
	"bytes"
	"database/sql"
	"encoding/json"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"gm-session-manager/internal/auth"
	"gm-session-manager/internal/db/sqlc"
	"gm-session-manager/internal/enum"
	"gm-session-manager/internal/perm"
	"gm-session-manager/internal/route"
	"gm-session-manager/internal/web/core"
	"gm-session-manager/internal/web/views"
)

// doFile posts a multipart form with one file field.
func (e testEnv) doFile(
	t *testing.T,
	path, cookie string,
	fields url.Values,
	fileField, fileName, content string,
	wrap ...func(io.Reader) io.Reader,
) *httptest.ResponseRecorder {
	t.Helper()
	var body bytes.Buffer
	mw := multipart.NewWriter(&body)
	for k, vs := range fields {
		for _, v := range vs {
			_ = mw.WriteField(k, v)
		}
	}
	if fileField != "" {
		fw, _ := mw.CreateFormFile(fileField, fileName)
		_, _ = fw.Write([]byte(content))
	}
	_ = mw.Close()
	var r io.Reader = &body
	for _, f := range wrap {
		r = f(r)
	}
	req := httptest.NewRequestWithContext(t.Context(), http.MethodPost, path, r)
	req.Header.Set("Content-Type", mw.FormDataContentType())
	req.RemoteAddr = lanAddr
	req.AddCookie(&http.Cookie{Name: auth.CookieName, Value: cookie})
	w := httptest.NewRecorder()
	e.router.ServeHTTP(w, req)
	return w
}

// TestImageAccess: images are the GM's; a player sees one (name and
// picture only) once a block they can read links it.
func TestImageAccess(t *testing.T) {
	t.Parallel()
	e := newTestEnv(t)
	ctx := t.Context()
	gm := e.token(t, enum.RoleAdmin)
	player := e.token(t, enum.RolePlayer)

	w := e.doFile(t, route.Path(route.CampaignImages, e.campaignID), gm, url.Values{
		"name": {
			"Red dragon",
		},
		"url":         {"https://example.com/dragon.png"},
		"category":    {"Monster"},
		"description": {"Secret lair notes"},
	}, "", "", "")
	if w.Code != http.StatusSeeOther {
		t.Fatalf("create: %d %s", w.Code, w.Body)
	}
	imgs, _ := e.q().ListImages(ctx, sqlc.ListImagesParams{CampaignID: e.campaignID})
	if len(imgs) != 1 || imgs[0].Category != "Monster" {
		t.Fatalf("images %+v", imgs)
	}
	img := imgs[0]
	page, file := route.Path(route.Image, img.ID), route.Path(route.ImageFile, img.ID)

	// The display window is public, so it is not among the GM's pages.
	for _, path := range []string{route.Path(route.CampaignImages, e.campaignID), page, file} {
		if w := e.do(t, http.MethodGet, path, player, nil, false); w.Code < 400 {
			t.Errorf("player %s: %d", path, w.Code)
		}
		if w := e.do(t, http.MethodGet, path, gm, nil, false); w.Code >= 400 {
			t.Errorf("gm %s: %d", path, w.Code)
		}
	}

	note, _ := e.q().
		CreateNote(ctx, sqlc.CreateNoteParams{CampaignID: e.campaignID, Kind: "generic", Title: "Lore"})
	hidden, _ := e.q().CreateBlock(ctx, sqlc.CreateBlockParams{NoteID: note.ID, Visibility: "gm"})
	shared, _ := e.q().
		CreateBlock(ctx, sqlc.CreateBlockParams{NoteID: note.ID, Visibility: "players"})
	snapshot := func(blockID int64, cookie string) {
		t.Helper()
		linkImage(t, e, blockID, img.ID, cookie)
	}

	if w := e.do(
		t,
		http.MethodGet,
		page,
		gm,
		nil,
		false,
	); !strings.Contains(
		w.Body.String(),
		"Hidden from players",
	) {
		t.Errorf("gm page before any link does not say hidden: %d", w.Code)
	}
	snapshot(hidden.ID, gm)
	if w := e.do(t, http.MethodGet, page, player, nil, false); w.Code != http.StatusNotFound {
		t.Errorf("linked from a gm block: %d", w.Code)
	}
	// A player cannot link an image into their own block to see it.
	own, _ := e.q().
		CreateNote(ctx, sqlc.CreateNoteParams{CampaignID: e.campaignID, Kind: "generic", Title: "Mine", OwnerCharacterID: core.NullID(e.characterID)})
	ownBlock, _ := e.q().
		CreateBlock(ctx, sqlc.CreateBlockParams{NoteID: own.ID, Visibility: "owner"})
	snapshot(ownBlock.ID, player)
	if w := e.do(t, http.MethodGet, page, player, nil, false); w.Code != http.StatusNotFound {
		t.Errorf("linked by the player's own snapshot: %d", w.Code)
	}
	// In a block both edit, the player's snapshot of a version may land
	// before the GM's: the GM's link still lands.
	both, _ := e.q().
		CreateBlock(ctx, sqlc.CreateBlockParams{NoteID: note.ID, Visibility: "players", PlayersCanEdit: true})
	snapshot(both.ID, player)
	if w := e.do(t, http.MethodGet, page, player, nil, false); w.Code != http.StatusNotFound {
		t.Errorf("linked by the player's snapshot of a shared block: %d", w.Code)
	}
	snapshot(both.ID, gm)
	if w := e.do(t, http.MethodGet, page, player, nil, false); w.Code != http.StatusOK {
		t.Errorf("gm snapshot of the same version: %d", w.Code)
	}
	snapshot(shared.ID, gm)
	w = e.do(t, http.MethodGet, page, player, nil, false)
	if w.Code != http.StatusOK || !strings.Contains(w.Body.String(), "Red dragon") {
		t.Fatalf("linked from a players block: %d", w.Code)
	}
	for _, secret := range []string{"Secret lair notes", "Monster", "example.com"} {
		if strings.Contains(w.Body.String(), secret) {
			t.Errorf("player page leaks %q", secret)
		}
	}
	if w := e.do(
		t,
		http.MethodGet,
		file,
		player,
		nil,
		false,
	); w.Code != http.StatusFound ||
		w.Header().Get("Location") != "https://example.com/dragon.png" {
		t.Errorf("player file: %d %q", w.Code, w.Header().Get("Location"))
	}
	if w := e.do(
		t,
		http.MethodGet,
		page,
		gm,
		nil,
		false,
	); !strings.Contains(
		w.Body.String(),
		"Seen by all players",
	) {
		t.Errorf("gm page after a players link does not say seen by all: %d", w.Code)
	}
}

// linkImage has cookie snapshot block blockID with one link to image imageID.
func linkImage(t *testing.T, e testEnv, blockID, imageID int64, cookie string) {
	t.Helper()
	snap := map[string]any{
		"version": 1, "doc": json.RawMessage(`{"type":"doc","content":[]}`), "text": "",
		"links": []map[string]any{{"type": "image", "id": imageID}},
	}
	// The snapshot only lands at a version the block has reached.
	if err := e.q().
		SetBlockVersion(t.Context(), sqlc.SetBlockVersionParams{ID: blockID, Version: 1}); err != nil {
		t.Fatal(err)
	}
	if w := e.doJSON(
		t,
		route.Path(route.BlockSnapshot, blockID),
		cookie,
		snap,
	); w.Code != http.StatusNoContent {
		t.Fatalf("snapshot with an image link: %d %s", w.Code, w.Body)
	}
}

// TestImageSeenBy: the GM sees which characters can see an image, and the
// players' access follows the same rule.
func TestImageSeenBy(t *testing.T) {
	t.Parallel()
	e := newTestEnv(t)
	ctx := t.Context()
	gm := e.token(t, enum.RoleAdmin)
	first := e.token(t, enum.RolePlayer)
	other, err := e.q().
		CreateCharacterWithSheet(ctx, sqlc.CreateCharacterWithSheetParams{CampaignID: e.campaignID, Name: "Borin", System: "dnd5e", SheetJson: "{}"})
	if err != nil {
		t.Fatal(err)
	}
	second, _, err := e.mgr.IssuePlayer(ctx, other.ID)
	if err != nil {
		t.Fatal(err)
	}
	if w := e.doFile(
		t,
		route.Path(route.CampaignImages, e.campaignID),
		gm,
		url.Values{"name": {"Hidden shrine"}, "url": {"https://example.com/shrine.png"}},
		"",
		"",
		"",
	); w.Code != http.StatusSeeOther {
		t.Fatalf("create: %d %s", w.Code, w.Body)
	}
	imgs, _ := e.q().ListImages(ctx, sqlc.ListImagesParams{CampaignID: e.campaignID})
	if len(imgs) != 1 {
		t.Fatalf("images %+v", imgs)
	}
	img := imgs[0]
	note, _ := e.q().
		CreateNote(ctx, sqlc.CreateNoteParams{CampaignID: e.campaignID, Kind: "generic", Title: "Whispers"})
	block, _ := e.q().
		CreateBlock(ctx, sqlc.CreateBlockParams{NoteID: note.ID, Visibility: "listed"})
	if err := e.q().
		AddBlockAudience(ctx, sqlc.AddBlockAudienceParams{BlockID: block.ID, CharacterID: e.characterID}); err != nil {
		t.Fatal(err)
	}
	linkImage(t, e, block.ID, img.ID, gm)

	body := e.do(t, http.MethodGet, route.Path(route.Image, img.ID), gm, nil, false).Body.String()
	// Borin is on the page anyway (the look picker), so the line must end at Alice.
	if !strings.Contains(body, "Seen by Alice</span>") ||
		strings.Contains(body, "Seen by all players") {
		t.Errorf("gm page does not name only the audience")
	}
	if body := e.do(
		t,
		http.MethodGet,
		route.Path(route.CampaignImages, e.campaignID),
		gm,
		nil,
		false,
	).Body.String(); !strings.Contains(
		body,
		"Show Hidden shrine on display, players can see it",
	) {
		t.Errorf("gm list does not mark the image as seen")
	}
	file := route.Path(route.ImageFile, img.ID)
	if w := e.do(t, http.MethodGet, file, first, nil, false); w.Code != http.StatusFound {
		t.Errorf("audience player: %d", w.Code)
	}
	if w := e.do(t, http.MethodGet, file, second, nil, false); w.Code != http.StatusNotFound {
		t.Errorf("player outside the audience: %d", w.Code)
	}

	// Linked only from Borin's own block: Borin sees it, the GM is not told.
	if w := e.doFile(
		t,
		route.Path(route.CampaignImages, e.campaignID),
		gm,
		url.Values{"name": {"Diary sketch"}, "url": {"https://example.com/sketch.png"}},
		"",
		"",
		"",
	); w.Code != http.StatusSeeOther {
		t.Fatalf("create: %d %s", w.Code, w.Body)
	}
	imgs, _ = e.q().ListImages(ctx, sqlc.ListImagesParams{CampaignID: e.campaignID, Q: "Diary"})
	if len(imgs) != 1 {
		t.Fatalf("images %+v", imgs)
	}
	diary, _ := e.q().
		CreateNote(ctx, sqlc.CreateNoteParams{CampaignID: e.campaignID, Kind: "generic", Title: "Diary", OwnerCharacterID: core.NullID(other.ID)})
	own, _ := e.q().CreateBlock(ctx, sqlc.CreateBlockParams{NoteID: diary.ID, Visibility: "owner"})
	if err := e.q().
		AddBlockLink(ctx, sqlc.AddBlockLinkParams{SourceNoteID: diary.ID, SourceBlockID: own.ID, TargetImageID: core.NullID(imgs[0].ID)}); err != nil {
		t.Fatal(err)
	}
	if w := e.do(
		t,
		http.MethodGet,
		route.Path(route.ImageFile, imgs[0].ID),
		second,
		nil,
		false,
	); w.Code != http.StatusFound {
		t.Errorf("owner of the linking block: %d", w.Code)
	}
	if body := e.do(
		t,
		http.MethodGet,
		route.Path(route.Image, imgs[0].ID),
		gm,
		nil,
		false,
	).Body.String(); !strings.Contains(
		body,
		"Hidden from players",
	) {
		t.Errorf("gm page reveals a link from a player's own block")
	}

	// A link from another campaign's note grants this campaign's players nothing.
	camp, err := e.q().
		CreateCampaign(ctx, sqlc.CreateCampaignParams{Name: "Elsewhere", System: "dnd5e", Edition: "2024"})
	if err != nil {
		t.Fatal(err)
	}
	far, _ := e.q().
		CreateNote(ctx, sqlc.CreateNoteParams{CampaignID: camp.ID, Kind: "generic", Title: "Far away"})
	farBlock, _ := e.q().
		CreateBlock(ctx, sqlc.CreateBlockParams{NoteID: far.ID, Visibility: "players"})
	if err := e.q().
		AddBlockLink(ctx, sqlc.AddBlockLinkParams{SourceNoteID: far.ID, SourceBlockID: farBlock.ID, TargetImageID: core.NullID(img.ID)}); err != nil {
		t.Fatal(err)
	}
	if w := e.do(t, http.MethodGet, file, second, nil, false); w.Code != http.StatusNotFound {
		t.Errorf("linked from another campaign's players block: %d", w.Code)
	}
}

func TestImageUploadOnlyPictures(t *testing.T) {
	t.Parallel()
	e := newTestEnv(t)
	gm := e.token(t, enum.RoleAdmin)
	path := route.Path(route.CampaignImages, e.campaignID)
	if w := e.doFile(
		t,
		path,
		gm,
		url.Values{"name": {"Notes"}},
		"file",
		"x.png",
		"<html>not a picture</html>",
	); w.Code != http.StatusUnprocessableEntity {
		t.Errorf("html upload: %d", w.Code)
	}
	if w := e.doFile(
		t,
		path,
		gm,
		url.Values{"name": {"Nothing"}},
		"",
		"",
		"",
	); w.Code != http.StatusUnprocessableEntity {
		t.Errorf("no link or file: %d", w.Code)
	}
	png := "\x89PNG\r\n\x1a\n" + strings.Repeat("\x00", 32)
	if w := e.doFile(
		t,
		path,
		gm,
		url.Values{"name": {"Map"}},
		"file",
		"map.png",
		png,
	); w.Code != http.StatusSeeOther {
		t.Fatalf("png upload: %d %s", w.Code, w.Body)
	}
	imgs, _ := e.q().ListImages(t.Context(), sqlc.ListImagesParams{CampaignID: e.campaignID})
	if len(imgs) != 1 || !imgs[0].AttachmentID.Valid {
		t.Fatalf("images %+v", imgs)
	}
	w := e.do(t, http.MethodGet, route.Path(route.ImageFile, imgs[0].ID), gm, nil, false)
	if w.Code != http.StatusOK || w.Header().Get("Content-Type") != "image/png" {
		t.Errorf("file: %d %s", w.Code, w.Header().Get("Content-Type"))
	}
	// Only the PNG is on disk: the refused upload's file went at once.
	files, _ := os.ReadDir(e.app.attachmentsDir())
	if len(files) != 1 {
		t.Fatalf("files after uploads: %d", len(files))
	}
	// Deleting the image takes its file too (back-dated past the upload guard).
	old := time.Now().Add(-time.Hour)
	if err := os.Chtimes(
		filepath.Join(e.app.attachmentsDir(), files[0].Name()),
		old,
		old,
	); err != nil {
		t.Fatal(err)
	}
	if w := e.do(
		t,
		http.MethodPost,
		route.Path(route.ImageDelete, imgs[0].ID),
		gm,
		nil,
		true,
	); w.Code >= http.StatusMultipleChoices {
		t.Fatalf("delete: %d", w.Code)
	}
	if files, _ := os.ReadDir(e.app.attachmentsDir()); len(files) != 0 {
		t.Errorf("files after delete: %d", len(files))
	}
}

// TestImageFileCache: a file URL with the image's current version is cached
// for good; without it, or with a stale one, it is not.
func TestImageFileCache(t *testing.T) {
	t.Parallel()
	e := newTestEnv(t)
	ctx := t.Context()
	gm := e.token(t, enum.RoleAdmin)
	create := func(name, field, file, content string, form url.Values) sqlc.GetImageRow {
		t.Helper()
		form.Set("name", name)
		if w := e.doFile(
			t,
			route.Path(route.CampaignImages, e.campaignID),
			gm,
			form,
			field,
			file,
			content,
		); w.Code != http.StatusSeeOther {
			t.Fatalf("create %s: %d %s", name, w.Code, w.Body)
		}
		imgs, _ := e.q().ListImages(ctx, sqlc.ListImagesParams{CampaignID: e.campaignID, Q: name})
		img, err := e.q().GetImage(ctx, imgs[0].ID)
		if err != nil {
			t.Fatal(err)
		}
		return img
	}
	linked := create("Linked", "", "", "", url.Values{"url": {"https://example.com/a.png"}})
	uploaded := create(
		"Uploaded",
		"file",
		"map.png",
		"\x89PNG\r\n\x1a\n"+strings.Repeat("\x00", 32),
		url.Values{},
	)
	oldLink := perm.ImageVersion(linked.Url, linked.AttachmentID)
	relink := url.Values{
		"name":       {"Linked"},
		"url":        {"https://example.com/b.png"},
		"was_name":   {"Linked"},
		"was_url":    {"https://example.com/a.png"},
		"was_source": {oldLink},
	}
	if w := e.doFile(
		t,
		route.Path(route.Image, linked.ID),
		gm,
		relink,
		"",
		"",
		"",
	); w.Code != http.StatusSeeOther {
		t.Fatalf("relink: %d", w.Code)
	}
	linked, _ = e.q().GetImage(ctx, linked.ID)

	list := e.do(
		t,
		http.MethodGet,
		route.Path(route.CampaignImages, e.campaignID),
		gm,
		nil,
		false,
	).Body.String()
	for _, img := range []sqlc.GetImageRow{linked, uploaded} {
		if want := imageItem(img).Src(); !strings.Contains(list, want) {
			t.Errorf("list lacks %s", want)
		}
	}

	for _, tc := range []struct {
		name string
		img  sqlc.GetImageRow
		v    string
		want string
	}{
		{"link current", linked, perm.ImageVersion(linked.Url, linked.AttachmentID), cacheForever},
		{"link stale", linked, oldLink, "no-store"},
		{"link bare", linked, "", "no-store"},
		{"upload current", uploaded, perm.ImageVersion(uploaded.Url, uploaded.AttachmentID), cacheForever},
		{"upload bare", uploaded, "", cacheAttachment},
	} {
		w := e.do(
			t,
			http.MethodGet,
			route.Path(route.ImageFile, tc.img.ID)+"?v="+tc.v,
			gm,
			nil,
			false,
		)
		if got := w.Header().Get("Cache-Control"); w.Code >= 400 || got != tc.want {
			t.Errorf("%s: %d %q, want %q", tc.name, w.Code, got, tc.want)
		}
	}
}

// TestAssetCache: assets whose content can change at a URL (ours, htmx, the
// vendor aliases) revalidate by ETag; versioned vendor files are cached for good.
func TestAssetCache(t *testing.T) {
	t.Parallel()
	e := newTestEnv(t)
	get := func(path, ifNoneMatch string) *httptest.ResponseRecorder {
		t.Helper()
		req := httptest.NewRequestWithContext(t.Context(), http.MethodGet, path, nil)
		req.RemoteAddr = lanAddr
		if ifNoneMatch != "" {
			req.Header.Set("If-None-Match", ifNoneMatch)
		}
		w := httptest.NewRecorder()
		e.router.ServeHTTP(w, req)
		return w
	}
	for _, path := range []string{"/assets/js/app.js", "/assets/js/live.js", "/assets/css/output.css", "/assets/vendor/htmx-ws.js", "/assets/vendor/tiptap-core.js"} {
		w := get(path, "")
		etag := w.Header().Get("ETag")
		if w.Code != http.StatusOK || etag == "" || w.Header().Get("Cache-Control") != "no-cache" {
			t.Fatalf("%s: %d etag %q cache %q", path, w.Code, etag, w.Header().Get("Cache-Control"))
		}
		if w := get(path, etag); w.Code != http.StatusNotModified {
			t.Errorf("%s revalidated: %d", path, w.Code)
		}
		if w := get(path, `"stale"`); w.Code != http.StatusOK {
			t.Errorf("%s stale tag: %d", path, w.Code)
		}
	}
	if w := get(
		"/assets/vendor/@floating-ui/core@1.8.0/index.js",
		"",
	); w.Code != http.StatusOK ||
		!strings.Contains(w.Header().Get("Cache-Control"), "immutable") {
		t.Errorf("vendor: %d %q", w.Code, w.Header().Get("Cache-Control"))
	}
}

// TestImageImport: the GM maps columns, merges two spellings into one
// category and leaves a row out.
func TestImageImport(t *testing.T) {
	t.Parallel()
	e := newTestEnv(t)
	ctx := t.Context()
	gm := e.token(t, enum.RoleAdmin)
	csvFile := "Title,Kind,Image\nMira,Person,https://x.test/mira.png\nOld Tom,person,https://x.test/tom.png\nThe Keep,Area,https://x.test/keep.png\nBroken,Area,not a link\n"
	w := e.doFile(
		t,
		route.Path(route.CampaignImagesImport, e.campaignID),
		gm,
		nil,
		"file",
		"all.csv",
		csvFile,
	)
	if w.Code != http.StatusSeeOther {
		t.Fatalf("upload: %d %s", w.Code, w.Body)
	}
	review := w.Header().Get("Location")
	w = e.do(t, http.MethodGet, review, gm, nil, false)
	if w.Code != http.StatusOK || !strings.Contains(w.Body.String(), "not an http(s) link") {
		t.Fatalf("review: %d", w.Code)
	}
	// Importing can take a while: the form shows a busy indicator.
	if !strings.Contains(w.Body.String(), "data-busy") ||
		!strings.Contains(w.Body.String(), `data-slot="spinner"`) {
		t.Errorf("review has no loading indicator")
	}
	// Links can be checked in the browser: one status cell per importable row.
	if !strings.Contains(w.Body.String(), "data-check-links") ||
		strings.Count(w.Body.String(), "data-link-status") != 3 {
		t.Errorf("review has no link check")
	}
	// Rows can be filtered by status, and the link check is the primary action.
	if !strings.Contains(w.Body.String(), `name="filter_status"`) ||
		!strings.Contains(w.Body.String(), "data-show-broken") {
		t.Errorf("rows toolbar misses the status filter or the results line")
	}
	form := url.Values{
		views.ImportColName: {
			"0",
		},
		views.ImportColLink:        {"2"},
		views.ImportColCategory:    {"1"},
		views.ImportColDescription: {"-1"},
		// "person" is split from "Person"; "Area" is merged into "Person"'s target.
		views.ImportCatSource: {"Area", "Person", "person"},
		views.ImportCatTarget: {"Folk", "Folk", "NPC"},
		// The broken row is refused even if ticked.
		views.ImportRowsField: {"0-3"},
	}
	// The rows refresh shows each row under its new category.
	w = e.do(t, http.MethodGet, review+"?"+form.Encode(), gm, nil, true)
	body := w.Body.String()
	if !strings.Contains(body, `data-category="=NPC"`) ||
		strings.Contains(body, `data-category="=Area"`) {
		t.Errorf("rows do not follow the category targets")
	}
	// Merged values are boxed together, and categories sort by name.
	if strings.Count(body, "data-merged") != 1 || !strings.Contains(body, "Merged into Folk") {
		t.Errorf("merged categories not marked")
	}
	if strings.Index(body, `value="Folk"`) > strings.Index(body, `value="NPC"`) {
		t.Errorf("categories not sorted by name")
	}
	if w := e.do(t, http.MethodPost, review, gm, form, false); w.Code != http.StatusSeeOther {
		t.Fatalf("commit: %d %s", w.Code, w.Body)
	}
	imgs, _ := e.q().ListImages(ctx, sqlc.ListImagesParams{CampaignID: e.campaignID})
	got := map[string]string{}
	for _, i := range imgs {
		got[i.Name] = i.Category
	}
	want := map[string]string{"Mira": "Folk", "Old Tom": "NPC", "The Keep": "Folk"}
	if fmt.Sprint(got) != fmt.Sprint(want) {
		t.Errorf("imported %v, want %v", got, want)
	}
	w = e.do(t, http.MethodGet, review, gm, nil, false)
	if w.Code != http.StatusNotFound {
		t.Errorf("import kept after commit: %d", w.Code)
	}
	if back := `href="` + route.Path(
		route.CampaignImagesImport,
		e.campaignID,
	) + `"`; !strings.Contains(
		w.Body.String(),
		back,
	) {
		t.Errorf("expired import does not link back to the upload page")
	}
}

// TestImageImportByLink: the CSV can come from a link instead of a file.
func TestImageImportByLink(t *testing.T) {
	t.Parallel()
	csvServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/list.csv" {
			http.NotFound(w, r)
			return
		}
		_, _ = w.Write([]byte("name,link\nMira,https://x.test/mira.png\n"))
	}))
	defer csvServer.Close()
	e := newTestEnv(t)
	gm := e.token(t, enum.RoleAdmin)
	path := route.Path(route.CampaignImagesImport, e.campaignID)
	w := e.doFile(t, path, gm, url.Values{"url": {csvServer.URL + "/list.csv"}}, "", "", "")
	if w.Code != http.StatusSeeOther {
		t.Fatalf("link import: %d %s", w.Code, w.Body)
	}
	if w := e.do(
		t,
		http.MethodGet,
		w.Header().Get("Location"),
		gm,
		nil,
		false,
	); w.Code != http.StatusOK ||
		!strings.Contains(w.Body.String(), "Mira") {
		t.Errorf("review: %d", w.Code)
	}
	for _, link := range []string{csvServer.URL + "/missing.csv", "ftp://x.test/a.csv", ""} {
		if w := e.doFile(
			t,
			path,
			gm,
			url.Values{"url": {link}},
			"",
			"",
			"",
		); w.Code != http.StatusUnprocessableEntity {
			t.Errorf("link %q: %d", link, w.Code)
		}
	}
}

func TestGuessMapping(t *testing.T) {
	t.Parallel()
	const none = noImportColumn
	tests := []struct {
		name string
		csv  string
		want views.ImportMapping
	}{
		{
			"header names",
			"\xef\xbb\xbfname,link,category\na,https://x/a,Person\n",
			views.ImportMapping{Name: 0, Link: 1, Category: 2, Description: none},
		},
		{
			"links found by their values, columns never reused",
			"A,B,C,D,E\nBarrel,Person,https://x/b.jpg,,Brilinta\nKeep,Area,https://x/k.jpg,,Brilinta\n",
			views.ImportMapping{Name: 0, Link: 2, Category: none, Description: none},
		},
		{
			"partial header matches",
			"Picture Link,Title,Kind,Short description\nhttps://x/a,Mira,Person,Innkeeper\n",
			views.ImportMapping{Name: 1, Link: 0, Category: 2, Description: 3},
		},
		{
			"no links still picks a link column",
			"name,other\nMira,x\n",
			views.ImportMapping{Name: 0, Link: 1, Category: none, Description: none},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			header, rows, err := parseCSV(strings.NewReader(tt.csv))
			if err != nil {
				t.Fatal(err)
			}
			if got := guessMapping(header, rows); got != tt.want {
				t.Errorf("mapping %+v, want %+v", got, tt.want)
			}
		})
	}
}

// TestImageImportKeepOnly: a master file is narrowed to one campaign
// spelled two ways, and ticks keep pointing at the right CSV rows.
func TestImageImportKeepOnly(t *testing.T) {
	t.Parallel()
	e := newTestEnv(t)
	ctx := t.Context()
	gm := e.token(t, enum.RoleAdmin)
	csvFile := "Name,Link,Campaign\n" +
		"Mira,https://x.test/0.png,Brilinta\n" +
		"Tom,https://x.test/1.png,Other\n" +
		"Keep,https://x.test/2.png,brilinta\n" +
		"Inn,https://x.test/3.png,Brilinta\n"
	w := e.doFile(
		t,
		route.Path(route.CampaignImagesImport, e.campaignID),
		gm,
		nil,
		"file",
		"all.csv",
		csvFile,
	)
	review := w.Header().Get("Location")
	if w := e.do(
		t,
		http.MethodGet,
		review,
		gm,
		nil,
		false,
	); !strings.Contains(w.Body.String(), "Campaign") ||
		!strings.Contains(w.Body.String(), "Brilinta") {
		t.Fatalf("overview misses the Campaign column")
	}
	form := url.Values{
		views.ImportKeepCol: {"2"},
		views.ImportKeepVal: {"=Brilinta", "=brilinta"},
		// Inn (row 3) is unticked: a filtered-out row must not shift it.
		views.ImportRowsField: {"!3"},
	}
	body := e.do(t, http.MethodGet, review+"?"+form.Encode(), gm, nil, true).Body.String()
	if strings.Contains(body, `data-name="Tom"`) || !strings.Contains(body, "Keeping 3 of 4 rows") {
		t.Errorf("filter not applied")
	}
	if w := e.do(t, http.MethodPost, review, gm, form, false); w.Code != http.StatusSeeOther {
		t.Fatalf("commit: %d %s", w.Code, w.Body)
	}
	imgs, _ := e.q().ListImages(ctx, sqlc.ListImagesParams{CampaignID: e.campaignID})
	var names []string
	for _, i := range imgs {
		names = append(names, i.Name)
	}
	if fmt.Sprint(names) != "[Keep Mira]" {
		t.Errorf("imported %v, want [Keep Mira]", names)
	}
}

func TestKeepValues(t *testing.T) {
	t.Parallel()
	rows := [][]string{{"Brilinta"}, {"other"}, {"brilinta"}, {""}, {"Brilinta"}}
	vals, tooMany := keepValues(rows, 0, map[string]bool{"brilinta": true})
	got := fmt.Sprint(vals)
	if want := "[{ 1 false} {Brilinta 2 false} {brilinta 1 true} {other 1 false}]"; tooMany ||
		got != want {
		t.Errorf("values %s, want %s", got, want)
	}
	var many [][]string
	for i := range maxKeepValues + 1 {
		many = append(many, []string{fmt.Sprint(i)})
	}
	if vals, tooMany := keepValues(many, 0, nil); !tooMany || vals != nil {
		t.Errorf("no cap above %d values", maxKeepValues)
	}
}

func TestParseRowSet(t *testing.T) {
	t.Parallel()
	tests := []struct {
		in   string
		want string // ticked rows of 6, as x and .
	}{
		{"", "......"},
		{"0-2,4", "xxx.x."},
		{"1,3,5", ".x.x.x"},
		{"!", "xxxxxx"},
		{"!1-2", "x..xxx"},
		{"4-99", "....xx"},
		{"3-1,x,-2,2-y", "......"},
	}
	for _, tt := range tests {
		t.Run(tt.in, func(t *testing.T) {
			var got strings.Builder
			for _, on := range parseRowSet(tt.in, 6) {
				got.WriteString(map[bool]string{true: "x", false: "."}[on])
			}
			if got.String() != tt.want {
				t.Errorf("got %s, want %s", got.String(), tt.want)
			}
		})
	}
}

// TestImportRowLimits: a row the image editor would later refuse to save is
// never imported. Lengths count characters, as validate's max does.
func TestImportRowLimits(t *testing.T) {
	t.Parallel()
	link := "https://x.test/a.png"
	tests := []struct {
		name, title, link, category, description, problem string
	}{
		{"fits", "Mira", link, "Folk", strings.Repeat("é", maxDescriptionLen), ""},
		{"long name", strings.Repeat("a", maxNameLen+1), link, "", "", "name too long"},
		{
			"long link",
			"Mira",
			link + "?" + strings.Repeat("a", maxLinkLen),
			"",
			"",
			"link too long",
		},
		{
			"long description",
			"Mira",
			link,
			"",
			strings.Repeat("a", maxDescriptionLen+1),
			"description too long",
		},
		{
			"long category",
			"Mira",
			link,
			strings.Repeat("a", maxCategoryLen+1),
			"",
			"category too long",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			imp := csvImport{
				Header: []string{"name", "link", "category", "description"},
				Rows:   [][]string{{tt.title, tt.link, tt.category, tt.description}},
			}
			v := views.ImportView{}
			buildReview(url.Values{}, imp, &v)
			if len(v.Rows) != 1 {
				t.Fatalf("rows = %d", len(v.Rows))
			}
			if r := v.Rows[0]; r.Problem != tt.problem || r.Ticked != (tt.problem == "") {
				t.Errorf("problem = %q ticked = %v, want %q", r.Problem, r.Ticked, tt.problem)
			}
		})
	}
}

func TestImportCategories(t *testing.T) {
	t.Parallel()
	rows := []views.ImportRow{
		{Category: "Person"},
		{Category: "person"},
		{Category: "PERSON"},
		{Category: "PERSON"},
		{Category: "Area"},
		{},
	}
	tests := []struct {
		name     string
		existing []sqlc.ImageCategory
		want     string // default target of the person spellings
	}{
		{"case variants start merged, normalized to lowercase", nil, "person"},
		{"an existing category wins", []sqlc.ImageCategory{{Name: "Person"}}, "Person"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cats := importCategories(rows, tt.existing)
			// Every value stays its own entry, so any of them can be split off.
			if len(cats) != 4 {
				t.Fatalf("categories %+v", cats)
			}
			for _, c := range cats {
				want := tt.want
				if c.Source == "Area" {
					want = "area"
				}
				if c.Target != want {
					t.Errorf("%q → %q, want %q", c.Source, c.Target, want)
				}
			}
		})
	}
}

// TestImageNPCLooks makes an NPC from an image, adds and switches looks, and
// checks players reach only revealed looks of revealed NPCs.
func TestImageNPCLooks(t *testing.T) {
	t.Parallel()
	e := newTestEnv(t)
	ctx := t.Context()
	gm := e.token(t, enum.RoleAdmin)
	player := e.token(t, enum.RolePlayer)
	newImage := func(campaignID int64, name, desc string) sqlc.Image {
		t.Helper()
		img, err := e.q().CreateImage(ctx, sqlc.CreateImageParams{
			CampaignID: campaignID,
			Name:       name,
			Url: sql.NullString{
				String: "https://example.com/" + name + ".png",
				Valid:  true,
			},
			Description: desc,
		})
		if err != nil {
			t.Fatal(err)
		}
		return img
	}
	travel := newImage(e.campaignID, "travel", "Wears a grey cloak")
	gown := newImage(e.campaignID, "gown", "")

	w := e.do(t, http.MethodPost, route.Path(route.ImageNpc, travel.ID), gm, url.Values{}, true)
	if w.Code != http.StatusNoContent {
		t.Fatalf("create NPC: %d %s", w.Code, w.Body)
	}
	npcs, _ := e.q().ListEntitiesByCampaign(ctx, e.campaignID)
	if len(npcs) != 1 || npcs[0].Name != "travel" ||
		w.Header().Get("HX-Redirect") != route.Path(route.Entity, npcs[0].ID) {
		t.Fatalf("NPCs %+v, redirect %q", npcs, w.Header().Get("HX-Redirect"))
	}
	npc := npcs[0]
	if !strings.Contains(
		npc.FieldsJson,
		`"description":{"value":"Wears a grey cloak","is_revealed":false}`,
	) {
		t.Errorf("fields %s", npc.FieldsJson)
	}
	looks := func() string {
		t.Helper()
		rows, err := e.q().ListEntityImages(ctx, npc.ID)
		if err != nil {
			t.Fatal(err)
		}
		var out []string
		for _, r := range rows {
			out = append(out, fmt.Sprintf("%s:%v:%v", r.Name, r.IsCurrent, r.IsRevealed))
		}
		return strings.Join(out, " ")
	}
	if got := looks(); got != "travel:true:false" {
		t.Fatalf("looks after create: %s", got)
	}
	base := route.Path(route.EntityImages, npc.ID)
	if w := e.do(
		t,
		http.MethodPost,
		base,
		gm,
		url.Values{"image": {fmt.Sprint(gown.ID)}},
		true,
	); w.Code != http.StatusOK {
		t.Fatalf("add look: %d %s", w.Code, w.Body)
	}
	if w := e.do(
		t,
		http.MethodPost,
		fmt.Sprintf("%s/%d/current", base, gown.ID),
		gm,
		nil,
		true,
	); w.Code != http.StatusOK {
		t.Fatalf("make current: %d %s", w.Code, w.Body)
	}
	if got := looks(); got != "gown:true:false travel:false:false" {
		t.Fatalf("looks after switch: %s", got)
	}
	other, _ := e.q().
		CreateCampaign(ctx, sqlc.CreateCampaignParams{Name: "Elsewhere", System: "dnd5e"})
	if w := e.do(
		t,
		http.MethodPost,
		base,
		gm,
		url.Values{"image": {fmt.Sprint(newImage(other.ID, "stray", "").ID)}},
		true,
	); w.Code != http.StatusUnprocessableEntity {
		t.Errorf("another campaign's image: %d", w.Code)
	}
	if w := e.do(
		t,
		http.MethodGet,
		route.Path(route.Image, gown.ID),
		gm,
		nil,
		false,
	); !strings.Contains(
		w.Body.String(),
		route.Path(route.Entity, npc.ID),
	) {
		t.Error("image page does not mention the NPC")
	}

	if err := e.q().
		UpdateEntity(ctx, sqlc.UpdateEntityParams{ID: npc.ID, Name: npc.Name, IsRevealed: true, FieldsJson: npc.FieldsJson}); err != nil {
		t.Fatal(err)
	}
	page, file := route.Path(route.Entity, npc.ID), route.Path(route.ImageFile, gown.ID)
	src := file + "?v="
	if w := e.do(t, http.MethodGet, file, player, nil, false); w.Code != http.StatusNotFound {
		t.Errorf("hidden look file: %d", w.Code)
	}
	if body := e.do(
		t,
		http.MethodGet,
		page,
		player,
		nil,
		false,
	).Body.String(); strings.Contains(body, src) ||
		strings.Contains(body, "grey cloak") {
		t.Error("player NPC page leaks a hidden look or field")
	}
	if w := e.do(
		t,
		http.MethodPost,
		fmt.Sprintf("%s/%d/reveal", base, gown.ID),
		gm,
		nil,
		true,
	); w.Code != http.StatusOK {
		t.Fatalf("reveal: %d %s", w.Code, w.Body)
	}
	if w := e.do(t, http.MethodGet, file, player, nil, false); w.Code != http.StatusFound {
		t.Errorf("revealed look file: %d", w.Code)
	}
	if body := e.do(
		t,
		http.MethodGet,
		page,
		player,
		nil,
		false,
	).Body.String(); !strings.Contains(
		body,
		src,
	) {
		t.Error("player NPC page misses the revealed look")
	}
	if w := e.do(
		t,
		http.MethodPost,
		fmt.Sprintf("%s/%d/unlink", base, gown.ID),
		gm,
		nil,
		true,
	); w.Code != http.StatusOK {
		t.Fatalf("unlink: %d %s", w.Code, w.Body)
	}
	if w := e.do(t, http.MethodGet, file, player, nil, false); w.Code != http.StatusNotFound {
		t.Errorf("unlinked look file: %d", w.Code)
	}
}

// TestCharacterLooks: a player adds looks to their own character; others
// see only revealed ones, and an image is an NPC's look or a character's.
func TestCharacterLooks(t *testing.T) {
	t.Parallel()
	e := newTestEnv(t)
	ctx := t.Context()
	gm := e.token(t, enum.RoleAdmin)
	alice := e.token(t, enum.RolePlayer)
	other, err := e.q().
		CreateCharacterWithSheet(ctx, sqlc.CreateCharacterWithSheetParams{CampaignID: e.campaignID, Name: "Bob", System: "dnd5e", SheetJson: "{}"})
	if err != nil {
		t.Fatal(err)
	}
	bob, _, err := e.mgr.IssuePlayer(ctx, other.ID)
	if err != nil {
		t.Fatal(err)
	}
	add := route.Path(route.CharacterImages, e.characterID)
	addLook := func(cookie, name string) *httptest.ResponseRecorder {
		t.Helper()
		return e.doFile(
			t,
			add,
			cookie,
			url.Values{"name": {name}, "url": {"https://example.com/" + name + ".png"}},
			"",
			"",
			"",
		)
	}
	for _, name := range []string{"travel", "disguise"} {
		if w := addLook(alice, name); w.Code >= 400 {
			t.Fatalf("add %s: %d %s", name, w.Code, w.Body)
		}
	}
	rows, _ := e.q().ListCharacterImages(ctx, e.characterID)
	var looks []string
	ids := map[string]int64{}
	for _, r := range rows {
		looks = append(looks, fmt.Sprintf("%s:%v:%v", r.Name, r.IsCurrent, r.IsRevealed))
		ids[r.Name] = r.ID
	}
	if got := strings.Join(looks, " "); got != "travel:true:true disguise:false:false" {
		t.Fatalf("looks %s", got)
	}
	for _, cookie := range []string{bob, gm} {
		if w := addLook(cookie, "intruder"); w.Code != http.StatusForbidden {
			t.Errorf("someone else adds a look: %d", w.Code)
		}
		if w := e.do(
			t,
			http.MethodPost,
			fmt.Sprintf("%s/%d/reveal", add, ids["disguise"]),
			cookie,
			nil,
			false,
		); w.Code != http.StatusForbidden {
			t.Errorf("someone else reveals a look: %d", w.Code)
		}
	}
	file := func(name string) string { return route.Path(route.ImageFile, ids[name]) }
	for _, tc := range []struct {
		cookie, name string
		want         int
	}{{bob, "travel", http.StatusFound}, {bob, "disguise", http.StatusNotFound}, {alice, "disguise", http.StatusFound}} {
		if w := e.do(t, http.MethodGet, file(tc.name), tc.cookie, nil, false); w.Code != tc.want {
			t.Errorf("%s file: %d, want %d", tc.name, w.Code, tc.want)
		}
	}

	// Bob sees Alice's current look in their fight, while it is revealed.
	enc, _ := e.q().
		CreateEncounter(ctx, sqlc.CreateEncounterParams{CampaignID: e.campaignID, Name: "Ambush"})
	for _, ch := range []int64{e.characterID, other.ID} {
		if _, err := e.q().
			CreateCombatant(ctx, sqlc.CreateCombatantParams{EncounterID: enc.ID, CharacterID: core.NullID(ch), Name: "pc"}); err != nil {
			t.Fatal(err)
		}
	}
	if err := e.q().
		UpdateEncounterState(ctx, sqlc.UpdateEncounterStateParams{ID: enc.ID, Status: "active", Round: 1}); err != nil {
		t.Fatal(err)
	}
	combat := route.Path(route.CampaignCombat, e.campaignID)
	if body := e.do(
		t,
		http.MethodGet,
		combat,
		bob,
		nil,
		false,
	).Body.String(); !strings.Contains(
		body,
		file("travel")+"?v=",
	) {
		t.Error("combat misses the revealed portrait")
	}
	if w := e.do(
		t,
		http.MethodPost,
		fmt.Sprintf("%s/%d/current", add, ids["disguise"]),
		alice,
		nil,
		true,
	); w.Code != http.StatusOK {
		t.Fatalf("make current: %d %s", w.Code, w.Body)
	}
	if body := e.do(
		t,
		http.MethodGet,
		combat,
		bob,
		nil,
		false,
	).Body.String(); strings.Contains(body, file("disguise")) ||
		strings.Contains(body, file("travel")) {
		t.Error("combat shows a hidden or former portrait")
	}

	// Exclusive: a character's image cannot become an NPC's look, nor the reverse.
	bind := func(imageID int64, form url.Values) int {
		return e.do(t, http.MethodPost, route.Path(route.ImageNpc, imageID), gm, form, true).Code
	}
	if code := bind(ids["travel"], url.Values{}); code != http.StatusUnprocessableEntity {
		t.Errorf("NPC from a character's image: %d", code)
	}
	if npcs, _ := e.q().ListEntitiesByCampaign(ctx, e.campaignID); len(npcs) != 0 {
		t.Errorf("refused NPC was created: %+v", npcs)
	}
	mask, _ := e.q().
		CreateImage(ctx, sqlc.CreateImageParams{CampaignID: e.campaignID, Name: "mask", Url: sql.NullString{String: "https://example.com/mask.png", Valid: true}})
	if code := bind(mask.ID, url.Values{}); code != http.StatusNoContent {
		t.Fatalf("NPC from mask: %d", code)
	}
	if code := bind(
		mask.ID,
		url.Values{"character": {fmt.Sprint(other.ID)}},
	); code != http.StatusUnprocessableEntity {
		t.Errorf("character from an NPC's look: %d", code)
	}
	free, _ := e.q().
		CreateImage(ctx, sqlc.CreateImageParams{CampaignID: e.campaignID, Name: "free", Url: sql.NullString{String: "https://example.com/free.png", Valid: true}})
	if code := bind(
		free.ID,
		url.Values{"character": {fmt.Sprint(other.ID)}},
	); code != http.StatusNoContent {
		t.Fatalf("give to Bob: %d", code)
	}
	if rows, _ := e.q().
		ListCharacterImages(ctx, other.ID); len(rows) != 1 || !rows[0].IsCurrent ||
		!rows[0].IsRevealed {
		t.Errorf("Bob's looks %+v", rows)
	}
}

// TestEntityFieldLinks: [[links]] in NPC fields render as in notes, let
// players open images a revealed field links, and show in linked mentions.
func TestEntityFieldLinks(t *testing.T) {
	t.Parallel()
	e := newTestEnv(t)
	ctx := t.Context()
	gm := e.token(t, enum.RoleAdmin)
	player := e.token(t, enum.RolePlayer)
	tavern, _ := e.q().
		CreateImage(ctx, sqlc.CreateImageParams{CampaignID: e.campaignID, Name: "Tavern", Url: sql.NullString{String: "https://example.com/tavern.png", Valid: true}})
	plans, _ := e.q().
		CreateNote(ctx, sqlc.CreateNoteParams{CampaignID: e.campaignID, Kind: "generic", Title: "Secret plans"})
	if _, err := e.q().
		CreateBlock(ctx, sqlc.CreateBlockParams{NoteID: plans.ID, Visibility: "gm"}); err != nil {
		t.Fatal(err)
	}
	npc, _ := e.q().
		CreateEntity(ctx, sqlc.CreateEntityParams{CampaignID: e.campaignID, Kind: "npc", Name: "Mira", FieldsJson: "{}"})
	page, file := route.Path(route.Entity, npc.ID), route.Path(route.ImageFile, tavern.ID)
	post := func(path string, form url.Values) {
		t.Helper()
		if w := e.do(t, http.MethodPost, page+path, gm, form, true); w.Code != http.StatusOK {
			t.Fatalf("%s: %d %s", path, w.Code, w.Body)
		}
	}
	post(route.Reveal, url.Values{"revealed": {"true"}})
	for key, value := range map[string]string{
		"location": fmt.Sprintf("Upstairs at [[image:%d|Tavern]]", tavern.ID),
		"plots":    fmt.Sprintf("See [[note:%d|Secret plans]]", plans.ID),
	} {
		post(route.Fields, url.Values{"key": {key}})
		post(route.FieldsText, url.Values{"key": {key}, "value": {value}})
	}
	post(route.FieldsReveal, url.Values{"key": {"plots"}, "revealed": {"true"}})
	revealLocation := func(on bool) {
		t.Helper()
		form := url.Values{"key": {"location"}}
		if on {
			form.Set("revealed", "true")
		}
		post(route.FieldsReveal, form)
	}

	revealLocation(true)
	if w := e.do(t, http.MethodGet, file, player, nil, false); w.Code != http.StatusFound {
		t.Errorf("image from a revealed field: %d", w.Code)
	}
	body := e.do(t, http.MethodGet, page, player, nil, false).Body.String()
	if !strings.Contains(body, `href="`+route.Path(route.Image, tavern.ID)+`"`) ||
		!strings.Contains(body, `src="`+route.Path(route.ImageFile, tavern.ID)+`"`) {
		t.Error("player page misses the image link")
	}
	if strings.Contains(body, `href="`+route.Path(route.Note, plans.ID)+`"`) ||
		!strings.Contains(body, "Secret plans") {
		t.Error("a note the player cannot read should show as its label only")
	}
	for _, path := range []string{route.Path(route.Image, tavern.ID), route.Path(route.Note, plans.ID)} {
		if body := e.do(
			t,
			http.MethodGet,
			path,
			gm,
			nil,
			false,
		).Body.String(); !strings.Contains(
			body,
			page,
		) {
			t.Errorf("%s does not mention the NPC", path)
		}
	}

	revealLocation(false)
	if w := e.do(t, http.MethodGet, file, player, nil, false); w.Code != http.StatusNotFound {
		t.Errorf("image from a hidden field: %d", w.Code)
	}
}

// TestCombatNPCPortrait: the tracker shows an NPC's current look to the GM
// always, and to players only while both the NPC and the look are revealed.
func TestCombatNPCPortrait(t *testing.T) {
	t.Parallel()
	e := newTestEnv(t)
	ctx := t.Context()
	gm := e.token(t, enum.RoleAdmin)
	player := e.token(t, enum.RolePlayer)
	npc, _ := e.q().
		CreateEntity(ctx, sqlc.CreateEntityParams{CampaignID: e.campaignID, Kind: "npc", Name: "Mira", FieldsJson: "{}"})
	mask, _ := e.q().
		CreateImage(ctx, sqlc.CreateImageParams{CampaignID: e.campaignID, Name: "mask", Url: sql.NullString{String: "https://example.com/mask.png", Valid: true}})
	if err := e.q().
		LinkEntityImage(ctx, sqlc.LinkEntityImageParams{EntityID: npc.ID, ImageID: mask.ID}); err != nil {
		t.Fatal(err)
	}
	enc, _ := e.q().
		CreateEncounter(ctx, sqlc.CreateEncounterParams{CampaignID: e.campaignID, Name: "Ambush"})
	for _, cb := range []sqlc.CreateCombatantParams{{EncounterID: enc.ID, EntityID: core.NullID(npc.ID), Name: "Mira"}, {EncounterID: enc.ID, CharacterID: core.NullID(e.characterID), Name: "pc"}} {
		if _, err := e.q().CreateCombatant(ctx, cb); err != nil {
			t.Fatal(err)
		}
	}
	if err := e.q().
		UpdateEncounterState(ctx, sqlc.UpdateEncounterStateParams{ID: enc.ID, Status: "active", Round: 1}); err != nil {
		t.Fatal(err)
	}
	combat := fmt.Sprintf("%s?encounter=%d", route.Path(route.CampaignCombat, e.campaignID), enc.ID)
	src := route.Path(route.ImageFile, mask.ID)
	for _, tt := range []struct {
		name                      string
		npcRevealed, lookRevealed bool
		cookie                    string
		want                      bool
	}{
		{"GM sees a hidden look", false, false, gm, true},
		{"player misses a hidden look", true, false, player, false},
		{"player misses the look of a hidden NPC", false, true, player, false},
		{"player sees a revealed look", true, true, player, true},
	} {
		t.Run(tt.name, func(t *testing.T) {
			if err := e.q().
				UpdateEntity(ctx, sqlc.UpdateEntityParams{ID: npc.ID, Name: npc.Name, IsRevealed: tt.npcRevealed, FieldsJson: "{}"}); err != nil {
				t.Fatal(err)
			}
			if looks, _ := e.q().
				ListEntityImages(ctx, npc.ID); looks[0].IsRevealed != tt.lookRevealed {
				if err := e.q().
					ToggleEntityImageRevealed(ctx, sqlc.ToggleEntityImageRevealedParams{EntityID: npc.ID, ImageID: mask.ID}); err != nil {
					t.Fatal(err)
				}
			}
			if got := strings.Contains(
				e.do(t, http.MethodGet, combat, tt.cookie, nil, false).Body.String(),
				src,
			); got != tt.want {
				t.Errorf("portrait shown = %v, want %v", got, tt.want)
			}
		})
	}
}

// TestImageEditorKeepsOtherChanges: the editor posts the values it opened
// with; a save changes only what that page changed, and refuses to change a
// value another device changed since.
func TestImageEditorKeepsOtherChanges(t *testing.T) {
	t.Parallel()
	e := newTestEnv(t)
	ctx := t.Context()
	gm := e.token(t, enum.RoleAdmin)
	const link = "https://example.com/camp.png"
	img, err := e.q().
		CreateImage(ctx, sqlc.CreateImageParams{CampaignID: e.campaignID, Name: "Camp", Url: nullString(link), Description: "Smoky"})
	if err != nil {
		t.Fatal(err)
	}
	path := route.Path(route.Image, img.ID)
	version := perm.ImageVersion(img.Url, img.AttachmentID)
	page := e.do(t, http.MethodGet, path, gm, nil, false).Body.String()
	for _, want := range []string{`name="was_name" value="Camp"`, `name="was_description" value="Smoky"`, `name="was_url" value="` + link + `"`, `name="was_source" value="` + version + `"`, `hx-encoding="multipart/form-data"`} {
		if !strings.Contains(page, want) {
			t.Errorf("editor misses %s", want)
		}
	}
	// opened is the editor as a page loaded it with these stored values.
	opened := func(name, description, source string) url.Values {
		return url.Values{
			"name":        {name},
			"url":         {link},
			"category":    {""},
			"description": {description},
			"was_name": {
				name,
			},
			"was_url":         {link},
			"was_category":    {""},
			"was_description": {description},
			"was_source":      {source},
		}
	}
	other := func(name, link, description string) {
		t.Helper()
		if err := e.q().
			UpdateImage(ctx, sqlc.UpdateImageParams{ID: img.ID, Name: name, Url: nullString(link), Description: description}); err != nil {
			t.Fatal(err)
		}
	}
	stored := func() sqlc.GetImageRow {
		got, err := e.q().GetImage(ctx, img.ID)
		if err != nil {
			t.Fatal(err)
		}
		return got
	}

	// A page opened before another device changed the description renames
	// the image and keeps that description.
	form := opened("Camp", "Smoky", version)
	other("Camp", link, "Burned down")
	form.Set("name", "Old camp")
	if w := e.doFile(t, path, gm, form, "", "", ""); w.Code != http.StatusSeeOther {
		t.Fatalf("rename: %d %s", w.Code, w.Body)
	}
	if got := stored(); got.Name != "Old camp" || got.Description != "Burned down" ||
		got.Url.String != link {
		t.Errorf("after rename %+v", got)
	}

	// Both changed the description: refused, the other device's text stays.
	form = opened("Old camp", "Smoky", version)
	form.Set("description", "Rebuilt")
	if w := e.doFile(
		t,
		path,
		gm,
		form,
		"",
		"",
		"",
	); w.Code != http.StatusUnprocessableEntity ||
		!strings.Contains(w.Body.String(), "description") {
		t.Errorf("description conflict: %d %s", w.Code, w.Body)
	}
	if got := stored(); got.Description != "Burned down" {
		t.Errorf("conflict stored %q", got.Description)
	}

	// Another device replaced the picture: a new link from the stale page is refused.
	other("Old camp", "https://example.com/ruins.png", "Burned down")
	form = opened("Old camp", "Burned down", version)
	form.Set("url", "https://example.com/tents.png")
	if w := e.doFile(t, path, gm, form, "", "", ""); w.Code != http.StatusUnprocessableEntity {
		t.Errorf("picture conflict: %d %s", w.Code, w.Body)
	}
	if got := stored(); got.Url.String != "https://example.com/ruins.png" {
		t.Errorf("picture conflict stored %q", got.Url.String)
	}

	// A description stored with bare line breaks (the CSV import) is no
	// conflict: browsers post every line break as \r\n.
	other("Old camp", "https://example.com/ruins.png", "Line one\nLine two")
	ruins := stored()
	form = url.Values{
		"name": {
			"Old camp",
		},
		"url":         {"https://example.com/ruins.png"},
		"category":    {""},
		"description": {"Line one\r\nLine 2"},
		"was_name": {
			"Old camp",
		},
		"was_url":         {"https://example.com/ruins.png"},
		"was_category":    {""},
		"was_description": {"Line one\r\nLine two"},
		"was_source":      {perm.ImageVersion(ruins.Url, ruins.AttachmentID)},
	}
	if w := e.doFile(t, path, gm, form, "", "", ""); w.Code != http.StatusSeeOther {
		t.Fatalf("multi-line description: %d %s", w.Code, w.Body)
	}
	if got := stored(); !strings.HasSuffix(got.Description, "Line 2") {
		t.Errorf("multi-line description stored %q", got.Description)
	}

	// Another device saves while this post is still arriving (a slow
	// upload): the rename lands and the other device's description stays.
	cur := stored()
	form = opened(cur.Name, cur.Description, perm.ImageVersion(cur.Url, cur.AttachmentID))
	form.Set("name", "Ruins")
	slow := func(r io.Reader) io.Reader {
		return &hookReader{r: r, hook: func() { other(cur.Name, cur.Url.String, "Overgrown") }}
	}
	if w := e.doFile(t, path, gm, form, "", "", "", slow); w.Code != http.StatusSeeOther {
		t.Fatalf("save during another's: %d %s", w.Code, w.Body)
	}
	if got := stored(); got.Name != "Ruins" || got.Description != "Overgrown" {
		t.Errorf("save during another's stored %q %q", got.Name, got.Description)
	}
}

// hookReader runs hook once, at the first read: another device's change
// while a request body is still arriving.
type hookReader struct {
	r    io.Reader
	hook func()
}

func (h *hookReader) Read(p []byte) (int, error) {
	if h.hook != nil {
		h.hook()
		h.hook = nil
	}
	return h.r.Read(p)
}

// TestImageSearchLiteral: % and _ in a search are plain characters, not
// LIKE wildcards.
func TestImageSearchLiteral(t *testing.T) {
	t.Parallel()
	e := newTestEnv(t)
	ctx := t.Context()
	for _, name := range []string{"50% off", "500 gold", "a_b", "axb", `back\slash`} {
		if _, err := e.q().
			CreateImage(ctx, sqlc.CreateImageParams{CampaignID: e.campaignID, Name: name, Url: sql.NullString{String: "https://example.com/x.png", Valid: true}}); err != nil {
			t.Fatal(err)
		}
	}
	for q, want := range map[string]string{"50%": "50% off", "a_b": "a_b", `k\s`: `back\slash`, "OFF": "50% off"} {
		imgs, err := e.q().ListImages(ctx, sqlc.ListImagesParams{CampaignID: e.campaignID, Q: q})
		if err != nil || len(imgs) != 1 || imgs[0].Name != want {
			t.Errorf("search %q = %v %v, want only %q", q, imgs, err, want)
		}
	}
}

// TestImageImportLink: a row's link is edited in the held CSV, the row comes
// back alone (importable and ticked once fixed) and the import stores it.
func TestImageImportLink(t *testing.T) {
	t.Parallel()
	e := newTestEnv(t)
	ctx := t.Context()
	gm := e.token(t, enum.RoleAdmin)
	w := e.doFile(
		t,
		route.Path(route.CampaignImagesImport, e.campaignID),
		gm,
		nil,
		"file",
		"links.csv",
		"Name,Link\nMira,https://x.test/mira.png\nBad,not a link\n",
	)
	review := w.Header().Get("Location")
	token := review[strings.LastIndex(review, "/")+1:]
	link := route.Path(route.CampaignImagesImportLink, e.campaignID, token)
	// Ticked as app.js sends it: "!" and no unticked rows (the broken one is skipped).
	form := func(row, link string) url.Values {
		return url.Values{
			views.ImportColName: {"0"}, views.ImportColLink: {"1"},
			views.ImportColCategory: {"-1"}, views.ImportColDescription: {"-1"},
			views.ImportRowsField: {"!"}, views.ImportLinkRow: {row}, views.ImportLinkField: {link},
		}
	}
	body := e.do(t, http.MethodGet, review, gm, nil, false).Body.String()
	if !strings.Contains(body, `id="`+views.ImportLinkForm+`"`) ||
		strings.Count(body, `form="`+views.ImportLinkForm+`"`) != 2 {
		t.Errorf("rows lack their link inputs or the link form is missing")
	}
	// A named input would make the link form send every row's link with each edit.
	if strings.Contains(body, `name="`+views.ImportLinkField+`"`) {
		t.Errorf("row link inputs must have no name")
	}
	// Mira unticked: the run "0-1" spans the broken row, which the edit still ticks.
	edit := form("1", " https://x.test/fixed.png ")
	edit.Set(views.ImportRowsField, "!0-1")
	w = e.do(t, http.MethodPost, link, gm, edit, true)
	row := w.Body.String()
	if w.Code != http.StatusOK || strings.Count(row, "<tr") != 1 ||
		!strings.Contains(row, `value="https://x.test/fixed.png"`) ||
		!strings.Contains(row, `data-preview-src="https://x.test/fixed.png"`) ||
		strings.Contains(
			row,
			"not an http(s) link",
		) || !strings.Contains(row, `aria-checked="true"`) {
		t.Fatalf("edited row: %d %s", w.Code, row)
	}
	// The edit stays: the next review shows it.
	body = e.do(t, http.MethodGet, review, gm, nil, true).Body.String()
	if !strings.Contains(body, `value="https://x.test/fixed.png"`) {
		t.Errorf("review lost the edited link")
	}
	if w := e.do(
		t,
		http.MethodPost,
		review,
		gm,
		form("", ""),
		false,
	); w.Code != http.StatusSeeOther {
		t.Fatalf("commit: %d %s", w.Code, w.Body)
	}
	imgs, _ := e.q().ListImages(ctx, sqlc.ListImagesParams{CampaignID: e.campaignID})
	got := map[string]string{}
	for _, i := range imgs {
		got[i.Name] = i.Url.String
	}
	if want := "map[Bad:https://x.test/fixed.png Mira:https://x.test/mira.png]"; fmt.Sprint(
		got,
	) != want {
		t.Errorf("imported %v, want %s", got, want)
	}
}

func TestImageImportLinkRefused(t *testing.T) {
	t.Parallel()
	e := newTestEnv(t)
	gm := e.token(t, enum.RoleAdmin)
	w := e.doFile(
		t,
		route.Path(route.CampaignImagesImport, e.campaignID),
		gm,
		nil,
		"file",
		"links.csv",
		"Name,Link\nMira,https://x.test/mira.png\n",
	)
	review := w.Header().Get("Location")
	token := review[strings.LastIndex(review, "/")+1:]
	tests := []struct {
		name  string
		token string
		row   string
		link  string
		want  int
	}{
		{"row past the end", token, "1", "https://x.test/a.png", http.StatusUnprocessableEntity},
		{"negative row", token, "-1", "https://x.test/a.png", http.StatusUnprocessableEntity},
		{
			"link too long",
			token,
			"0",
			"https://x.test/" + strings.Repeat("a", maxLinkLen),
			http.StatusUnprocessableEntity,
		},
		{"unknown token", "nope", "0", "https://x.test/a.png", http.StatusNotFound},
	}
	for _, tc := range tests {
		path := route.Path(route.CampaignImagesImportLink, e.campaignID, tc.token)
		form := url.Values{views.ImportLinkRow: {tc.row}, views.ImportLinkField: {tc.link}}
		// An htmx request gets a 422 toast for an expired import, a plain one the 404 page.
		if w := e.do(t, http.MethodPost, path, gm, form, false); w.Code != tc.want {
			t.Errorf("%s: %d, want %d", tc.name, w.Code, tc.want)
		}
	}
}

// TestCSVImportsSetCell: an import fetched before an edit keeps its old cell.
func TestCSVImportsSetCell(t *testing.T) {
	t.Parallel()
	s := csvImports{dir: t.TempDir()}
	token, err := s.put(
		csvImport{CampaignID: 1, Header: []string{"A"}, Rows: [][]string{{"old"}, {"x"}}},
	)
	if err != nil {
		t.Fatal(err)
	}
	before, _ := s.get(token, 1)
	after, ok, err := s.setCell(token, 1, 0, 0, " new ")
	if err != nil || !ok || after.Rows[0][0] != "new" || before.Rows[0][0] != "old" {
		t.Errorf("after %v (%v), before %v", after.Rows, ok, before.Rows)
	}
	if cur, _ := s.get(token, 1); cur.Rows[0][0] != "new" || cur.Rows[1][0] != "x" {
		t.Errorf("stored %v", cur.Rows)
	}
	for _, bad := range []struct {
		token    string
		campaign int64
		row, col int
	}{{"nope", 1, 0, 0}, {token, 2, 0, 0}, {token, 1, 2, 0}, {token, 1, 0, 1}, {token, 1, -1, 0}} {
		if _, ok, _ := s.setCell(bad.token, bad.campaign, bad.row, bad.col, "z"); ok {
			t.Errorf("setCell(%+v) accepted", bad)
		}
	}
}

// writeImportFile puts a file straight into an imports folder.
func writeImportFile(t *testing.T, dir, name, content string) {
	t.Helper()
	if err := os.WriteFile(filepath.Join(dir, name), []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
}

// importFiles lists the file names in an imports folder.
func importFiles(t *testing.T, dir string) []string {
	t.Helper()
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	var names []string
	for _, e := range entries {
		names = append(names, e.Name())
	}
	return names
}

// TestCSVImportsPersist: an import and its review form survive a restart;
// dropping or evicting one deletes its files; load cleans up what it cannot use.
func TestCSVImportsPersist(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	s := csvImports{dir: dir}
	token, err := s.put(csvImport{
		CampaignID: 1, Source: "all.csv", Header: []string{"A"}, Rows: [][]string{{"old"}, {"x"}},
	})
	if err != nil {
		t.Fatal(err)
	}
	if _, ok, err := s.setCell(token, 1, 0, 0, "new"); !ok || err != nil {
		t.Fatalf("setCell: %v %v", ok, err)
	}
	form := url.Values{views.ImportRowsField: {"!1"}, views.ImportCatTarget: {"a", "b"}}
	if ok, err := s.setForm(token, 1, form); !ok || err != nil {
		t.Fatalf("setForm: %v %v", ok, err)
	}
	if ok, _ := s.setForm(token, 2, form); ok {
		t.Errorf("setForm accepted another campaign")
	}

	fresh := csvImports{dir: dir}
	if err := fresh.load(); err != nil {
		t.Fatal(err)
	}
	want, _ := s.get(token, 1)
	got, ok := fresh.get(token, 1)
	if !ok || fmt.Sprint(got.Rows) != fmt.Sprint(want.Rows) || got.Rows[0][0] != "new" ||
		got.form.Encode() != form.Encode() || got.Source != "all.csv" || got.CampaignID != 1 ||
		!got.Expires.Equal(want.Expires) || !got.Created.Equal(want.Created) {
		t.Errorf("loaded %+v (%v), want %+v", got, ok, want)
	}

	// Garbage, expired and oddly named files go; so does a half-written one.
	expired, _ := json.Marshal(csvImport{CampaignID: 1, Expires: time.Now().Add(-time.Hour)})
	writeImportFile(t, dir, "AAAAAAAAAAAAAAAAAAAAAAAAAA.json", string(expired))
	writeImportFile(t, dir, "BBBBBBBBBBBBBBBBBBBBBBBBBB.json", "{not json")
	writeImportFile(t, dir, "CCCCCCCCCCCCCCCCCCCCCCCCCC.form", "orphan form")
	writeImportFile(t, dir, "notes.txt", "x")
	writeImportFile(t, dir, "123.tmp", "x")
	again := csvImports{dir: dir}
	if err := again.load(); err != nil {
		t.Fatal(err)
	}
	if names := importFiles(t, dir); fmt.Sprint(names) != fmt.Sprint(
		[]string{token + importFormExt, token + importDataExt},
	) {
		t.Errorf("files after load: %v", names)
	}

	again.drop(token)
	if names := importFiles(t, dir); len(names) != 0 {
		t.Errorf("drop left %v", names)
	}
}

func TestCSVImportsEvictDeletesFiles(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	s := csvImports{dir: dir}
	var first string
	for i := range maxImports + 1 {
		token, err := s.put(
			csvImport{CampaignID: 1, Header: []string{"A"}, Rows: [][]string{{"x"}}},
		)
		if err != nil {
			t.Fatal(err)
		}
		if i == 0 {
			first = token
		}
	}
	if _, ok := s.get(first, 1); ok {
		t.Errorf("oldest import not evicted")
	}
	if _, err := os.Stat(filepath.Join(dir, first+importDataExt)); !os.IsNotExist(err) {
		t.Errorf("evicted import's file remains: %v", err)
	}
	if n := len(importFiles(t, dir)); n != maxImports {
		t.Errorf("%d files, want %d", n, maxImports)
	}
}

// TestImageImportResume: the saved review form comes back on a plain visit,
// a category edit answers without rows, and only this campaign's imports are
// listed and reachable.
func TestImageImportResume(t *testing.T) {
	t.Parallel()
	e := newTestEnv(t)
	gm := e.token(t, enum.RoleAdmin)
	csvFile := "Title,Kind,Image\nMira,Person,https://x.test/mira.png\nOld Tom,person,https://x.test/tom.png\n"
	w := e.doFile(
		t,
		route.Path(route.CampaignImagesImport, e.campaignID),
		gm,
		nil,
		"file",
		"heroes.csv",
		csvFile,
	)
	if w.Code != http.StatusSeeOther {
		t.Fatalf("upload: %d %s", w.Code, w.Body)
	}
	review := w.Header().Get("Location")
	token := review[strings.LastIndex(review, "/")+1:]
	statePath := route.Path(route.CampaignImagesImportState, e.campaignID, token)

	form := url.Values{
		views.ImportColName: {"0"}, views.ImportColLink: {"2"}, views.ImportColCategory: {"1"},
		views.ImportColDescription: {"-1"},
		views.ImportCatSource:      {"Person", "person"}, views.ImportCatTarget: {"Folk", "NPC"},
		views.ImportRowsField: {"!0"},
	}
	if w := e.do(
		t,
		http.MethodPost,
		statePath,
		gm,
		url.Values{"x": {"1"}},
		false,
	); w.Code != http.StatusUnprocessableEntity {
		t.Errorf("state without rows: %d", w.Code)
	}
	// Both rows start ticked.
	ticksBefore := strings.Count(
		e.do(t, http.MethodGet, review, gm, nil, false).Body.String(), `aria-checked="true"`,
	)
	if w := e.do(t, http.MethodPost, statePath, gm, form, false); w.Code != http.StatusNoContent {
		t.Fatalf("state: %d %s", w.Code, w.Body)
	}

	// A plain visit shows the saved targets and ticks: row 0 is not ticked.
	body := e.do(t, http.MethodGet, review, gm, nil, false).Body.String()
	if !strings.Contains(body, `data-category="=Folk"`) ||
		!strings.Contains(body, `data-category="=NPC"`) {
		t.Errorf("saved category targets not shown")
	}
	if n := strings.Count(body, `aria-checked="true"`); n != ticksBefore-1 {
		t.Errorf("saved ticks not shown: %d ticked, want %d", n, ticksBefore-1)
	}

	// A category edit answers the list and the filter bar, not the rows.
	req := httptest.NewRequestWithContext(
		t.Context(), http.MethodGet, review+"?"+form.Encode(), nil,
	)
	req.Header.Set("HX-Request", "true")
	req.Header.Set(headerHXTarget, "div#"+views.ImportCategoriesID)
	req.RemoteAddr = lanAddr
	req.AddCookie(&http.Cookie{Name: auth.CookieName, Value: gm})
	rec := httptest.NewRecorder()
	e.router.ServeHTTP(rec, req)
	part := rec.Body.String()
	if rec.Code != http.StatusOK || !strings.Contains(part, `id="import-filter"`) ||
		!strings.Contains(
			part,
			`id="import-categories"`,
		) || strings.Contains(part, "data-import-row") {
		t.Errorf("category refresh: %d, %q", rec.Code, part)
	}

	// Another campaign neither lists nor reaches the import.
	other := e.campaignID + 1000
	for method, p := range map[string]string{
		http.MethodGet:  route.Path(route.CampaignImagesImportReview, other, token),
		http.MethodPost: route.Path(route.CampaignImagesImportState, other, token),
	} {
		if w := e.do(t, method, p, gm, form, false); w.Code != http.StatusNotFound {
			t.Errorf("%s %s: %d, want 404", method, p, w.Code)
		}
	}
	discard := route.Path(route.CampaignImagesImportDiscard, other, token)
	if w := e.do(t, http.MethodPost, discard, gm, nil, false); w.Code != http.StatusNotFound {
		t.Errorf("discard from another campaign: %d, want 404", w.Code)
	}
	if page := e.do(
		t, http.MethodGet, route.Path(route.CampaignImagesImport, e.campaignID), gm, nil, false,
	).Body.String(); !strings.Contains(page, "heroes.csv") || !strings.Contains(page, "Unfinished imports") {
		t.Errorf("upload page does not list the import")
	}
	if got := e.app.imports.list(other); len(got) != 0 {
		t.Errorf("listed for another campaign: %v", got)
	}

	// Discard removes it and its files.
	if w := e.do(
		t,
		http.MethodPost,
		route.Path(route.CampaignImagesImportDiscard, e.campaignID, token),
		gm,
		nil,
		false,
	); w.Code != http.StatusSeeOther {
		t.Fatalf("discard: %d", w.Code)
	}
	if _, ok := e.app.imports.get(token, e.campaignID); ok {
		t.Errorf("import still held")
	}
	if names := importFiles(t, filepath.Join(e.app.DataDir, ImportsDir)); len(names) != 0 {
		t.Errorf("files remain: %v", names)
	}
}

// A review refresh whose save fails still renders, with a warning; a tick save fails.
func TestImageImportSaveFails(t *testing.T) {
	t.Parallel()
	e := newTestEnv(t)
	gm := e.token(t, enum.RoleAdmin)
	token, err := e.app.imports.put(csvImport{
		CampaignID: e.campaignID,
		Header:     []string{"name", "link"},
		Rows:       [][]string{{"Mira", "https://x.test/mira.png"}},
	})
	if err != nil {
		t.Fatal(err)
	}
	// A file where the folder should be: every write fails.
	dir := t.TempDir()
	writeImportFile(t, dir, "blocked", "x")
	e.app.imports.dir = filepath.Join(dir, "blocked")

	form := url.Values{views.ImportRowsField: {"!"}}
	review := route.Path(route.CampaignImagesImportReview, e.campaignID, token)
	w := e.do(t, http.MethodGet, review+"?"+form.Encode(), gm, nil, true)
	if w.Code != http.StatusOK || !strings.Contains(w.Body.String(), views.ImportNotSaved) ||
		!strings.Contains(w.Body.String(), `id="import-review"`) {
		t.Errorf("refresh: %d, warning or review missing", w.Code)
	}
	state := route.Path(route.CampaignImagesImportState, e.campaignID, token)
	if w := e.do(
		t,
		http.MethodPost,
		state,
		gm,
		form,
		false,
	); w.Code != http.StatusInternalServerError {
		t.Errorf("tick save: %d, want 500", w.Code)
	}
}
