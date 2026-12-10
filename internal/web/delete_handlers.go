package web

import (
	"encoding/json"
	"io"
	"log/slog"
	"mime/multipart"
	"net/http"
	"path"

	"github.com/gin-gonic/gin"
	"github.com/gin-gonic/gin/binding"

	"gm-session-manager/internal/db/sqlc"
	"gm-session-manager/internal/export"
	"gm-session-manager/internal/hub"
	"gm-session-manager/internal/perm"
	"gm-session-manager/internal/route"
	"gm-session-manager/internal/web/core"
	"gm-session-manager/internal/web/views"
)

// maxCharacterFileBytes caps an imported character file.
const maxCharacterFileBytes = 2 << 20

// removeCharacter deletes a character for its player or the GM. It is only
// hidden: its devices are logged out and it leaves combat, and the GM can
// restore it with its notes and images.
func (a *App) removeCharacter(c *gin.Context) error {
	w, ch, ok := a.characterAccess(c)
	if !ok {
		return nil
	}
	if !perm.CanDeleteCharacter(w.Viewer, ch.ID) {
		a.Fail(c, http.StatusForbidden, "Only the player or the GM deletes a character.")
		return nil
	}
	var encounters, fallbacks []int64
	err := a.Store.InTx(c.Request.Context(), func(q *sqlc.Queries) error {
		var err error
		if encounters, err = q.ListEncounterIDsByCharacter(
			c.Request.Context(),
			core.NullID(ch.ID),
		); err != nil {
			return err
		}
		if err := q.SoftDeleteCharacter(c.Request.Context(), ch.ID); err != nil {
			return err
		}
		// The player app: its fallback build goes too (no rows at the table).
		if fallbacks, err = q.SoftDeleteFallbackOf(c.Request.Context(), ch.ID); err != nil {
			return err
		}
		for _, fb := range fallbacks {
			if err := q.DeleteCharacterSessions(c.Request.Context(), core.NullID(fb)); err != nil {
				return err
			}
		}
		// A removed caster stops concentrating, so what it held ends too.
		if err := endConcentration(
			c.Request.Context(),
			q,
			condOwner{characterID: ch.ID},
		); err != nil {
			return err
		}
		if err := q.DeleteCharacterSessions(c.Request.Context(), core.NullID(ch.ID)); err != nil {
			return err
		}
		for _, e := range encounters {
			if err := passTurn(
				c.Request.Context(),
				q,
				e,
				func(r sqlc.ListCombatantsRow) bool { return r.CharacterID.Int64 == ch.ID },
			); err != nil {
				return err
			}
		}
		return q.DeleteCharacterCombatants(c.Request.Context(), core.NullID(ch.ID))
	})
	if err != nil {
		return err
	}
	for _, id := range append(fallbacks, ch.ID) {
		a.Hub.CloseCharacter(id)
	}
	a.forgetGoneDevices(c.Request.Context())
	topics := []hub.Topic{
		{Kind: hub.TopicCampaign, ID: ch.CampaignID},
		{Kind: hub.TopicNotes, ID: ch.CampaignID},
	}
	for _, e := range encounters {
		topics = append(topics, hub.Topic{Kind: hub.TopicEncounter, ID: e})
	}
	a.Publish(c, ch.CampaignID, topics...)
	if w.Viewer.IsGM {
		a.Render(
			c,
			http.StatusOK,
			views.Flash("Deleted "+ch.Name+". You can restore it below.", false),
		)
		return nil
	}
	core.Redirect(c, route.Home)
	return nil
}

// deletedCharacter loads a deleted character for the GM.
func (a *App) deletedCharacter(c *gin.Context) (sqlc.Character, bool) {
	id, ok := a.IDParam(c, "character")
	if !ok {
		return sqlc.Character{}, false
	}
	ch, err := a.Store.GetCharacterAny(c.Request.Context(), id)
	return ch, a.Found(c, err)
}

func (a *App) restoreCharacter(c *gin.Context) error {
	ch, ok := a.deletedCharacter(c)
	if !ok {
		return nil
	}
	if err := a.Store.RestoreCharacter(c.Request.Context(), ch.ID); err != nil {
		return err
	}
	a.Changed(
		c,
		ch.CampaignID,
		hub.Topic{Kind: hub.TopicCampaign, ID: ch.CampaignID},
		hub.Topic{Kind: hub.TopicNotes, ID: ch.CampaignID},
	)
	return nil
}

// downloadCharacter is a character's file, in the shape the import reads.
func (a *App) downloadCharacter(c *gin.Context) error {
	ch, ok := a.deletedCharacter(c)
	if !ok {
		return nil
	}
	body, err := export.NewCharacterFile(ch).JSON()
	if err != nil {
		return err
	}
	c.Header(
		"Content-Disposition",
		`attachment; filename="`+path.Base(export.CharacterFileName(ch))+`"`,
	)
	c.Data(http.StatusOK, "application/json", body)
	return nil
}

// importCharacter adds a character from a downloaded or exported file (Add
// from file… on the campaign) as a new character with no devices.
func (a *App) importCharacter(c *gin.Context, camp sqlc.Campaign, fh *multipart.FileHeader) error {
	f, err := fh.Open()
	if err != nil {
		return err
	}
	defer func() { _ = f.Close() }()
	body, err := io.ReadAll(io.LimitReader(f, maxCharacterFileBytes))
	if err != nil {
		return err
	}
	cf, err := parseCharacterFile(body)
	if err != nil {
		return core.Userf("That is not a character file: %v", err)
	}
	if _, err := a.Store.CreateCharacterWithSheet(
		c.Request.Context(),
		sqlc.CreateCharacterWithSheetParams{
			CampaignID: camp.ID,
			Name:       cf.Name,
			System:     cf.System,
			Hp:         cf.HP,
			MaxHp:      cf.MaxHP,
			TempHp:     cf.TempHP,
			SheetJson:  string(cf.Sheet),
		},
	); err != nil {
		return err
	}
	// A file exported by an older version catches up now, not at the next
	// start. The character is saved already: a failure only waits for that start.
	if _, err := UpgradeSheets(c.Request.Context(), a.Store); err != nil {
		slog.Warn("sheet upgrade after import", "err", err)
	}
	a.Publish(c, camp.ID, hub.Topic{Kind: hub.TopicCampaign, ID: camp.ID})
	// The page reloads, which also closes the dialog the file came from.
	core.Redirect(c, route.Path(route.Campaign, camp.ID))
	return nil
}

// parseCharacterFile reads and checks a character file: its fields and the
// whole character as a command would leave it.
func parseCharacterFile(body []byte) (export.CharacterFile, error) {
	var cf export.CharacterFile
	if err := json.Unmarshal(body, &cf); err != nil {
		return cf, err
	}
	if err := binding.Validator.ValidateStruct(&cf); err != nil {
		return cf, err
	}
	if err := checkCharacterFileVersion(cf.Sheet); err != nil {
		return cf, err
	}
	return cf, normalizeCharacterFile(&cf)
}
