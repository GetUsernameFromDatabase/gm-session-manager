package views

import (
	"context"
	"net/url"
	"strings"

	"gm-session-manager/internal/route"
)

// Page tabs of the compendium page.
const (
	CompendiumTabBrowse   = "browse"
	CompendiumTabHomebrew = "homebrew"
	CompendiumTabImport   = "import"
)

// CompendiumBase is the compendium as campaign sees it (its sources and
// homebrew), or the whole compendium for 0. The campaign is in the path, so
// an address shows the same view to whoever opens it.
func CompendiumBase(campaign int64) string {
	if campaign == 0 {
		return route.Compendium
	}
	return route.Path(route.CampaignCompendium, campaign)
}

// CompendiumURL is the compendium list of campaign with query q.
func CompendiumURL(q url.Values, campaign int64) string {
	return CompendiumBase(campaign) + "?" + q.Encode()
}

type campaignCtxKey struct{}

// WithCampaign marks ctx as rendering inside campaign, so compendium links
// stay in it.
func WithCampaign(ctx context.Context, campaign int64) context.Context {
	return context.WithValue(ctx, campaignCtxKey{}, campaign)
}

// CompendiumPath is rest (e.g. "/entries/7") under the compendium of the
// campaign ctx renders in.
func CompendiumPath(ctx context.Context, rest string) string {
	return CompendiumBase(ctxCampaign(ctx)) + rest
}

// ctxCampaign is the campaign ctx renders in (0: the whole compendium).
func ctxCampaign(ctx context.Context) int64 {
	id, _ := ctx.Value(campaignCtxKey{}).(int64)
	return id
}

// EntryHref is an entry's page in the campaign ctx renders in.
func EntryHref(ctx context.Context, id int64) string {
	return CompendiumPath(ctx, route.Path(route.CompendiumEntry, id))
}

// CompendiumRest is path without its compendium base ("" for the list), so
// the GM's switcher can open the same page in another campaign.
func CompendiumRest(path string) string {
	if _, rest, ok := strings.Cut(path, route.Compendium); ok {
		return rest
	}
	return ""
}
