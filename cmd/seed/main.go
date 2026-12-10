// Command seed fills a data folder with a sample campaign for demos and browser checks. It drives
// the real app in-process through its HTTP routes, so validation and migrations stay honest.
package main

import (
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"html"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"

	"gm-session-manager/internal/auth"
	"gm-session-manager/internal/config"
	"gm-session-manager/internal/db"
	"gm-session-manager/internal/db/sqlc"
	"gm-session-manager/internal/enum"
	"gm-session-manager/internal/route"
	"gm-session-manager/internal/web"
	"gm-session-manager/internal/web/core"
	"gm-session-manager/internal/web/views"
)

const (
	// The GM acts from loopback, a player from a LAN address (the app's rule for who is the GM).
	gmAddr     = "127.0.0.1:50000"
	playerAddr = "192.168.1.20:51000"
	// The login only exists to get a GM session for this run; it is logged out at the end.
	seedUser    = "seed"
	seedPass    = "seed-only-password"
	srdDoc      = "srd-2024"
	importLimit = 15 * time.Minute
	campaign    = "The Emberfall Road"

	// Form fields posted from several places.
	fieldName = "name"
	fieldPick = "pick"
	fieldKind = "kind"
	fieldDoc  = "doc"

	// Keys and node types of the note editor's JSON (ProseMirror).
	pmType    = "type"
	pmDoc     = "doc"
	pmText    = "text"
	pmContent = "content"
)

// Everything below is sample content. The wizard choices are the part most likely to need a fix
// after a run: a refused step prints its fields and message, so edit the hero and run again.
type hero struct {
	name, class, background, species string
	// skills are the class's skill picks; the background's own are not offered again.
	skills []string
	// scores are str, dex, con, int, wis, cha before the background's increases.
	scores       [6]string
	plus2, plus1 string
	// choices is the "Choices" step: skills, traits, languages, spells and masteries.
	choices url.Values
	// equipment names option A or B for the class and the background.
	equipment    url.Values
	size, vision string
	backstory    string
	initiative   string
}

//nolint:goconst // sample content: repeated words are data, not shared values
var heroes = []hero{
	{
		name: "Brann Ironvale", class: "fighter", background: "soldier", species: "human",
		skills: []string{"perception", "survival"},
		scores: [6]string{"15", "12", "14", "8", "10", "10"},
		plus2:  "str", plus1: "con",
		choices: url.Values{
			"trait_skillful":       {"Stealth"},
			"trait_versatile":      {"Alert"},
			"trait_fighting-style": {"Defense"},
			"weapon_mastery":       {"Greatsword", "Longsword", "Handaxe"},
			"language":             {"Elvish", "Dwarvish"},
		},
		equipment: url.Values{"option_class": {"A"}, "option_background": {"A"}},
		size:      "medium", vision: "",
		backstory:  "A caravan guard who kept the Emberfall Road open through three bad winters.",
		initiative: "14",
	},
	{
		name: "Sela Quillfeather", class: "wizard", background: "sage", species: "elf",
		skills: []string{"investigation", "medicine"},
		scores: [6]string{"8", "14", "14", "15", "12", "10"},
		plus2:  "int", plus1: "con",
		choices: url.Values{
			"trait_elven-lineage":                 {"High Elf"},
			"trait_elven-lineage_ability":         {"Intelligence"},
			"trait_keen-senses":                   {"Perception"},
			"trait_versatile":                     {"Alert"},
			"language":                            {"Elvish", "Dwarvish"},
			"feat_magic-initiate_wizard_cantrips": {"Mage Hand", "Light"},
			"feat_magic-initiate_wizard_spell":    {"Shield"},
			"feat_magic-initiate_ability":         {"Intelligence"},
			"spell": {
				"fire-bolt",
				"ray-of-frost",
				"acid-splash",
				"mage-armor",
				"magic-missile",
				"burning-hands",
				"sleep",
				"detect-magic",
				"find-familiar",
			},
		},
		equipment: url.Values{"option_class": {"A"}, "option_background": {"A"}},
		size:      "medium", vision: "Darkvision 60 ft",
		backstory:  "A road-weary archivist chasing the ledgers of a burned monastery.",
		initiative: "17",
	},
	{
		name: "Odrin Stonehand", class: "cleric", background: "acolyte", species: "dwarf",
		skills: []string{"medicine", "persuasion"},
		scores: [6]string{"13", "10", "14", "10", "15", "8"},
		plus2:  "wis", plus1: "int",
		choices: url.Values{
			"trait_divine-order":                  {"Protector"},
			"language":                            {"Dwarvish", "Elvish"},
			"feat_magic-initiate_cleric_cantrips": {"Thaumaturgy", "Spare the Dying"},
			"feat_magic-initiate_cleric_spell":    {"Command"},
			"feat_magic-initiate_ability":         {"Wisdom"},
			"spell": {
				"guidance", "sacred-flame", "light",
				"bless", "cure-wounds", "healing-word", "shield-of-faith",
			},
		},
		equipment: url.Values{"option_class": {"A"}, "option_background": {"A"}},
		size:      "medium", vision: "Darkvision 120 ft",
		backstory:  "A temple keeper whose shrine lies somewhere under the cinders.",
		initiative: "9",
	},
}

type npc struct {
	name string
	// fields are key, text pairs; the first revealed ones show to players, the rest stay hidden.
	fields   [][2]string
	revealed int
}

//nolint:goconst // sample content: repeated words are data, not shared values
var npcs = []npc{
	{
		name: "Marta Hollowell",
		fields: [][2]string{
			{"role", "Innkeeper of the Gilded Stag"},
			{"secret", "Pays the Ashen Hand for silence."},
		},
		revealed: 1,
	},
	{
		name: "Captain Verrick",
		fields: [][2]string{
			{"role", "Watch captain of Emberfall"},
			{"goal", "Close the road before the next caravan."},
		},
		revealed: 2,
	},
	{
		name:     "Old Pim",
		fields:   [][2]string{{"role", "Ferryman"}, {"knows", "Where the cinder wolves den."}},
		revealed: 1,
	},
}

type note struct {
	title string
	kind  enum.NoteKind
	vis   enum.Visibility
	// who is the one character a listed note is for.
	who  string
	text string
}

var notes = []note{
	{
		"Session 1: Smoke on the Road", enum.NoteGameSession, enum.VisPlayers, "",
		"The caravan reached the Gilded Stag at dusk, and the sky to the north glowed orange.",
	},
	{
		"Secrets of Emberfall",
		enum.NoteGeneric,
		enum.VisGM,
		"",
		"The Ashen Hand burned the monastery. Marta pays them; Verrick suspects but cannot prove it.",
	},
	{
		"Rumors at the Stag", enum.NoteGeneric, enum.VisPlayers, "",
		"Travelers say the cinder wolves came down from the hills the night the monastery burned.",
	},
	{
		"A letter for Sela", enum.NoteGeneric, enum.VisListed, "Sela Quillfeather",
		"Your old mentor writes: the missing ledger is hidden behind the third shelf of the vault.",
	},
}

// monster is an SRD 2024 creature slug as the Open5e import names it.
type monster struct {
	slug  string
	count int
}

var (
	monsters = []monster{{"goblin-warrior", 2}, {"wolf", 1}}
	// foe is the NPC (named above) who joins the fight, with his initiative.
	foe     = "Captain Verrick"
	foeInit = "12"
	// monsterIni are the monsters' initiatives, in the order they are added.
	monsterIni = []string{"15", "11", "6"}
	encounter  = "Ambush at the Ferry"
	abilityKey = [6]string{"str", "dex", "con", "int", "wis", "cha"}
	reNumber   = regexp.MustCompile(`\d+`)
	reError    = regexp.MustCompile(`id="error-([^"]+)"[^>]*>([^<]*)`)
	reTag      = regexp.MustCompile(`<[^>]*>`)
	reSpace    = regexp.MustCompile(`\s+`)
)

// seeder runs the requests; a refused one panics with a [seedError] that [run] turns into an exit.
type seeder struct {
	ctx    context.Context
	app    *web.App
	router http.Handler
	gm     string
}

type seedError string

func (e seedError) Error() string { return string(e) }

func main() {
	data := flag.String("data", "", "data folder to fill (required)")
	force := flag.Bool("force", false, "delete the folder's existing database first")
	flag.Parse()
	if *data == "" {
		fmt.Fprintln(os.Stderr, "seed: --data <dir> is required")
		os.Exit(2)
	}
	if err := run(*data, *force); err != nil {
		fmt.Fprintln(os.Stderr, "seed:", err)
		os.Exit(1)
	}
}

func run(data string, force bool) (err error) {
	ctx, cancel := context.WithTimeout(context.Background(), importLimit)
	defer cancel()
	dbPath := filepath.Join(data, config.DatabaseFile)
	if _, statErr := os.Stat(dbPath); statErr == nil && !force {
		return fmt.Errorf("%s already exists; use --force to replace it", dbPath)
	}
	if err = os.MkdirAll(data, 0o750); err != nil {
		return err
	}
	if force {
		// Only the database: the compendium folder and the certificate are worth keeping.
		for _, suffix := range []string{"", "-wal", "-shm"} {
			if rmErr := os.Remove(
				dbPath + suffix,
			); rmErr != nil &&
				!errors.Is(rmErr, os.ErrNotExist) {
				return rmErr
			}
		}
	}
	gin.SetMode(gin.ReleaseMode)
	gin.DefaultWriter = io.Discard // the request log of the seed's own calls
	conn, err := db.Open(ctx, dbPath)
	if err != nil {
		return err
	}
	defer func() { _ = conn.Close() }()
	store := db.NewStore(conn)
	mgr := auth.NewManager(store, seedUser, seedPass)
	app := web.New(core.Deps{Auth: mgr, Store: store, DataDir: data, Port: config.DefaultPort})
	defer app.Close()
	if err = app.CleanAttachments(ctx); err != nil { // old files of a replaced database
		return err
	}
	token, _, err := mgr.LoginAdmin(ctx, seedUser, seedPass)
	if err != nil {
		return err
	}
	s := &seeder{ctx: ctx, app: app, router: app.Router(), gm: token}
	defer func() {
		if r := recover(); r != nil {
			se, ok := r.(seedError)
			if !ok {
				panic(r)
			}
			err = se
		}
	}()
	s.seed()
	return nil
}

// seed builds the campaign: the compendium first, since a new campaign starts with every source.
func (s *seeder) seed() {
	s.gmPost(
		"import SRD 2024",
		route.Compendium+route.CompendiumOpen5e,
		url.Values{fieldDoc: {srdDoc}},
	)
	s.waitImport()
	w := s.gmPost("create campaign", route.Campaigns, url.Values{fieldName: {campaign}})
	campID := lastID("create campaign", w)
	if c, err := s.app.Store.GetCampaign(s.ctx, campID); err != nil {
		panic(seedError("read campaign: " + err.Error()))
	} else if !c.OpenJoin { // players claim the sample characters from the join page
		s.gmPost("open join", route.Path(route.CampaignOpenJoin, campID), nil)
	}
	chars := map[string]int64{}
	for _, h := range heroes {
		chars[h.name] = s.makeHero(campID, h)
	}
	entities := map[string]int64{}
	for _, n := range npcs {
		entities[n.name] = s.makeNPC(campID, n)
	}
	for _, n := range notes {
		s.makeNote(campID, n, chars[n.who])
	}
	s.makeCombat(campID, chars, entities)
	s.send("GM logout", route.Logout, gmAddr, s.gm, "", "")
}

// waitImport polls the background import until it ends.
func (s *seeder) waitImport() {
	for {
		select {
		case <-s.ctx.Done():
			panic(seedError("the SRD import did not finish in time"))
		case <-time.After(time.Second):
		}
		job := s.app.ImportJob()
		if job.Failed {
			panic(seedError("SRD import failed: " + job.Msg))
		}
		if !job.Running {
			return
		}
	}
}

// makeHero joins as a visitor, runs the creation wizard and logs out again, so no
// device stays on the character; only the player sets up their character.
func (s *seeder) makeHero(campID int64, h hero) int64 {
	step := "join as " + h.name
	w := s.post(step, route.Path(route.JoinCreate, campID), playerAddr, "",
		url.Values{fieldName: {h.name}})
	id := lastID(step, w)
	cookie := ""
	for _, c := range w.Result().Cookies() {
		if c.Name == auth.CookieName {
			cookie = c.Value
		}
	}
	scores := url.Values{"mode": {"two"}, "plus2": {h.plus2}, "plus1": {h.plus1}}
	for i, k := range abilityKey {
		scores.Set(k, h.scores[i])
	}
	details := url.Values{
		fieldName: {h.name}, "backstory": {h.backstory}, "size": {h.size}, "vision": {h.vision},
	}
	for _, st := range []struct {
		name string
		form url.Values
	}{
		{"class", url.Values{fieldPick: {h.class}, "skill": h.skills}},
		{"background", url.Values{fieldPick: {h.background}}},
		{"species", url.Values{fieldPick: {h.species}}},
		{"abilities", scores},
		{"choices", h.choices},
		{"equipment", h.equipment},
		{"details", details},
		{"review", nil},
	} {
		s.post(
			h.name+": "+st.name,
			route.Path(route.CharacterCreateStep, id, st.name),
			playerAddr,
			cookie,
			st.form,
		)
	}
	s.send(step+" logout", route.Logout, playerAddr, cookie, "", "")
	return id
}

func (s *seeder) makeNPC(campID int64, n npc) int64 {
	w := s.gmPost("create NPC "+n.name, route.Path(route.CampaignEntities, campID),
		url.Values{fieldName: {n.name}})
	id := lastID("create NPC "+n.name, w)
	for i, f := range n.fields {
		form := url.Values{"key": {f[0]}, "value": {f[1]}}
		s.gmPost("add field "+f[0], route.Path(route.EntityFields, id), form)
		s.gmPost("set field "+f[0], route.Path(route.EntityFieldsText, id), form)
		if i < n.revealed {
			form.Set("revealed", "true")
			s.gmPost("reveal field "+f[0], route.Path(route.EntityFieldsReveal, id), form)
		}
	}
	// An NPC with nothing to show stays hidden from players.
	if n.revealed > 0 {
		s.gmPost("reveal "+n.name, route.Path(route.EntityReveal, id),
			url.Values{"revealed": {"true"}})
	}
	return id
}

func (s *seeder) makeNote(campID int64, n note, who int64) {
	w := s.gmPost("create note "+n.title, route.Path(route.CampaignNotes, campID),
		url.Values{"title": {n.title}, fieldKind: {string(n.kind)}})
	noteID := lastID("create note "+n.title, w)
	blocks, err := s.app.Store.ListReadableBlocks(
		s.ctx,
		sqlc.ListReadableBlocksParams{NoteID: noteID, IsGm: true},
	)
	if err != nil || len(blocks) == 0 {
		panic(seedError("note " + n.title + " has no block"))
	}
	block := blocks[0].ID
	if n.vis != enum.VisGM { // a new note's block is GM only
		access := url.Values{"visibility": {string(n.vis)}}
		if who != 0 {
			access.Set("audience", strconv.FormatInt(who, 10))
		}
		s.gmPost("share note "+n.title, route.Path(route.BlockAccess, block), access)
	}
	text := []any{map[string]any{pmType: pmText, pmText: n.text}}
	step := map[string]any{
		"stepType": "replace", "from": 1, "to": 1,
		"slice": map[string]any{pmContent: text},
	}
	s.sendJSON("write note "+n.title, route.Path(route.BlockSteps, block),
		map[string]any{"version": 0, "clientID": "seed", "steps": []any{step}})
	// Steps are stored, not applied: search and the saved document read the snapshot.
	doc := map[string]any{
		pmType: pmDoc, pmContent: []any{map[string]any{pmType: "paragraph", pmContent: text}},
	}
	s.sendJSON("save note "+n.title, route.Path(route.BlockSnapshot, block),
		map[string]any{"version": 1, pmDoc: doc, pmText: n.text, "links": []any{}})
}

// sendJSON posts a JSON body as the GM.
func (s *seeder) sendJSON(step, path string, v any) {
	body, err := json.Marshal(v)
	if err != nil {
		panic(seedError(err.Error()))
	}
	s.send(step, path, gmAddr, s.gm, "application/json", string(body))
}

// makeCombat adds the characters, one NPC and the monsters, sets initiative and starts the fight.
func (s *seeder) makeCombat(campID int64, chars, entities map[string]int64) {
	w := s.gmPost("create encounter", route.Path(route.CampaignEncounters, campID),
		url.Values{fieldName: {encounter}})
	enc := lastID("create encounter", w)
	add := route.Path(route.EncounterCombatants, enc)
	for _, h := range heroes {
		s.gmPost("add "+h.name, add,
			url.Values{fieldKind: {views.KindPC}, "id": {strconv.FormatInt(chars[h.name], 10)}})
	}
	s.gmPost("add "+foe, add,
		url.Values{fieldKind: {views.KindEntity}, "id": {strconv.FormatInt(entities[foe], 10)}})
	for _, m := range monsters {
		e, err := s.app.Store.GetCompendiumEntryBySlug(
			s.ctx,
			sqlc.GetCompendiumEntryBySlugParams{Kind: enum.KindMonster, Slug: m.slug},
		)
		if err != nil {
			panic(seedError("monster " + m.slug + " not in the compendium: " + err.Error()))
		}
		s.gmPost("add "+m.slug, add, url.Values{
			fieldKind: {views.KindMonster}, "id": {strconv.FormatInt(e.ID, 10)},
			"count": {strconv.Itoa(m.count)},
		})
	}
	rows, err := s.app.Store.ListCombatants(s.ctx, enc)
	if err != nil {
		panic(seedError(err.Error()))
	}
	monsterIdx := 0
	for _, r := range rows {
		roll := foeInit
		switch {
		case r.CharacterID.Valid:
			roll = heroInitiative(r.Name)
		case r.MonsterRef.Valid:
			roll = monsterIni[monsterIdx%len(monsterIni)]
			monsterIdx++
		}
		s.gmPost("initiative "+r.Name, route.Path(route.CombatantAction, r.ID, "initiative"),
			url.Values{"initiative": {roll}})
	}
	s.gmPost("start combat", route.Path(route.EncounterAction, enc, "start"), nil)
}

func heroInitiative(name string) string {
	for _, h := range heroes {
		if h.name == name {
			return h.initiative
		}
	}
	return "10"
}

// gmPost posts a form as the GM; post posts one as anybody.
func (s *seeder) gmPost(step, path string, form url.Values) *httptest.ResponseRecorder {
	return s.post(step, path, gmAddr, s.gm, form)
}

func (s *seeder) post(
	step, path, addr, cookie string,
	form url.Values,
) *httptest.ResponseRecorder {
	return s.send(step, path, addr, cookie, "", form.Encode())
}

// send runs one request and stops the seed on a refusal, with the page's error text.
func (s *seeder) send(
	step, path, addr, cookie, contentType, body string,
) *httptest.ResponseRecorder {
	req := httptest.NewRequestWithContext(s.ctx, http.MethodPost, path, strings.NewReader(body))
	if contentType == "" {
		contentType = "application/x-www-form-urlencoded"
	}
	req.Header.Set("Content-Type", contentType)
	req.RemoteAddr = addr
	if cookie != "" {
		//nolint:gosec // an in-process request: no browser, nothing is sent over a network
		req.AddCookie(&http.Cookie{Name: auth.CookieName, Value: cookie})
	}
	w := httptest.NewRecorder()
	s.router.ServeHTTP(w, req)
	if w.Code >= http.StatusBadRequest {
		panic(
			seedError(
				fmt.Sprintf(
					"%s: POST %s -> %d: %s",
					step,
					path,
					w.Code,
					refusal(w.Body.String()),
				),
			),
		)
	}
	return w
}

// refusal is the error fields a refused wizard page marks, else the page's text.
func refusal(body string) string {
	var out []string
	for _, m := range reError.FindAllStringSubmatch(body, -1) {
		out = append(out, m[1]+": "+strings.TrimSpace(html.UnescapeString(m[2])))
	}
	if len(out) > 0 {
		return strings.Join(out, "; ")
	}
	text := reSpace.ReplaceAllString(html.UnescapeString(reTag.ReplaceAllString(body, " ")), " ")
	if r := []rune(text); len(r) > 500 {
		text = string(r[:500])
	}
	return strings.TrimSpace(text)
}

// lastID is the last number in the redirect's address (an encounter's comes after its campaign's).
func lastID(step string, w *httptest.ResponseRecorder) int64 {
	nums := reNumber.FindAllString(w.Header().Get("Location"), -1)
	if len(nums) == 0 {
		panic(seedError(step + ": no id in redirect " + w.Header().Get("Location")))
	}
	id, err := strconv.ParseInt(nums[len(nums)-1], 10, 64)
	if err != nil {
		panic(seedError(step + ": " + err.Error()))
	}
	return id
}
