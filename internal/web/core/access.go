package core

import (
	"context"
	"database/sql"

	"gm-session-manager/internal/db/sqlc"
	"gm-session-manager/internal/enum"
	"gm-session-manager/internal/perm"
)

// EntryVisible reports whether a player in campaignID may see entry e.
func (a *App) EntryVisible(
	ctx context.Context,
	e sqlc.CompendiumEntry,
	campaignID int64,
) (bool, error) {
	if !e.Scoped || campaignID == 0 {
		return true, nil
	}
	linked, err := a.Store.ListEntryCampaigns(ctx, e.ID)
	return perm.CanSeeEntry(campaignID, e.Scoped, linked), err
}

// EntryBySlug finds an entry by kind and slug that a player in campaignID
// may see; [sql.ErrNoRows] otherwise.
func (a *App) EntryBySlug(
	ctx context.Context,
	kind enum.CompendiumKind,
	slug string,
	campaignID int64,
) (sqlc.CompendiumEntry, error) {
	e, err := a.Store.GetCompendiumEntryBySlug(
		ctx,
		sqlc.GetCompendiumEntryBySlugParams{Kind: kind, Slug: slug},
	)
	if err != nil {
		return e, err
	}
	visible, err := a.EntryVisible(ctx, e, campaignID)
	if err == nil && !visible {
		err = sql.ErrNoRows
	}
	return e, err
}
