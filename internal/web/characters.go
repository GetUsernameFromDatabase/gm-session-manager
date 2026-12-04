package web

// Character helpers any game system's handlers share: access, and what a
// change to a character publishes.

import (
	"context"
	"net/http"

	"github.com/gin-gonic/gin"

	"gm-session-manager/internal/db/sqlc"
	"gm-session-manager/internal/hub"
	"gm-session-manager/internal/perm"
	"gm-session-manager/internal/web/core"
)

// characterAccess loads a character the requester may view.
func (a *App) characterAccess(c *gin.Context) (core.Who, sqlc.Character, bool) {
	id, ok := a.IDParam(c, "character")
	if !ok {
		return core.Who{}, sqlc.Character{}, false
	}
	w, err := a.Whoami(c)
	if err != nil {
		a.ServerError(c, err)
		return w, sqlc.Character{}, false
	}
	if !perm.CanCharacter(w.Viewer, id, perm.ScopeView) {
		a.Fail(c, http.StatusForbidden, "That is not your character.")
		return w, sqlc.Character{}, false
	}
	ch, err := a.Store.GetCharacter(c.Request.Context(), id)
	return w, ch, a.Found(c, err)
}

// characterChanged pushes a character and the fights it is in.
func (a *App) characterChanged(c *gin.Context, ch sqlc.Character) {
	topics, err := a.characterTopics(c.Request.Context(), ch.ID)
	if err != nil {
		a.ServerError(c, err)
		return
	}
	a.Changed(c, ch.CampaignID, topics...)
}

// characterTopics are what a change to a character touches: the character
// and the fights it is in.
func (a *App) characterTopics(ctx context.Context, id int64) ([]hub.Topic, error) {
	topics := []hub.Topic{{Kind: hub.TopicCharacter, ID: id}}
	encounters, err := a.Store.ListEncounterIDsByCharacter(ctx, core.NullID(id))
	for _, e := range encounters {
		topics = append(topics, hub.Topic{Kind: hub.TopicEncounter, ID: e})
	}
	return topics, err
}
