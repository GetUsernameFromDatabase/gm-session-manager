package views

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"strings"

	"gm-session-manager/internal/compendium"
	"gm-session-manager/internal/db/sqlc"
	"gm-session-manager/internal/web/utils"

	"github.com/a-h/templ"
)

// HTML attribute names that Go helpers put in [templ.Attributes].
const (
	AttrAriaLabel       = "aria-label"
	AttrAriaPressed     = "aria-pressed"
	AttrAriaDescribedby = "aria-describedby"
	AttrAriaInvalid     = "aria-invalid"
	AttrInputmode       = "inputmode"
	AttrMin             = "min"
	AttrHxGet           = "hx-get"
	AttrHxTarget        = "hx-target"
	AttrHxSwap          = "hx-swap"
)

// InputmodeNumeric brings up the number pad.
const InputmodeNumeric = "numeric"

// SwapInner is the hx-swap that replaces the target's contents.
const SwapInner = "innerHTML"

// Values of boolean-like ARIA attributes.
const (
	AriaTrue  = "true"
	AriaFalse = "false"
)

// Link targets and labels that more than one view repeats.
const (
	TargetBlank = "_blank"
	LabelNone   = "None"
	LabelOther  = "Other"
	LabelArmor  = "Armor"
	LabelName   = "Name"
	ValNone     = "none"
)

// ToJSON is v as JSON, for an attribute value (hx-vals, data-*).
func ToJSON(v any) string {
	b, _ := json.Marshal(v)
	return string(b)
}

// Plural is "1 spell" or "2 spells".
func Plural(n int, noun string) string {
	return fmt.Sprintf("%d %s%s", n, noun, utils.IfElse(n == 1, "", "s"))
}

// Capitalized are keys such as damage types as names: "fire" is "Fire".
func Capitalized(keys []string) []string {
	out := make([]string, len(keys))
	for i, k := range keys {
		out[i] = strings.ToUpper(k[:1]) + k[1:]
	}
	return out
}

// Nav keys for [Layout.Active].
const (
	NavHome       = "home"
	NavCharacter  = "character"
	NavCombat     = "combat"
	NavNotes      = "notes"
	NavEntities   = "entities"
	NavCompendium = "compendium"
	NavImages     = "images"
	NavFiles      = "files"
	NavAtHome     = "at-home"
)

// Layout is the frame around every page.
type Layout struct {
	Title string
	// IsGM shows the GM navigation.
	IsGM bool
	// PlayerApp is the player app (--player): a Characters link for everyone.
	PlayerApp bool
	// Campaign is the campaign the page belongs to (0 for none).
	CampaignID   int64
	CampaignName string
	// CharacterID is the player's character, for the player navigation.
	CharacterID int64
	Active      string
	// HasSession shows the logout button.
	HasSession bool
	// WS connects the page to the hub; nil for pages without live updates.
	WS *WS
	// Modules are extra ES module scripts (the notes editor).
	Modules []string
	// Requests are the join requests waiting for the GM, in every campaign.
	Requests []PendingGroup
	// Switch is the GM's campaign switcher (compendium, files); nil elsewhere.
	Switch *CampaignSwitch
	// StaleBooks are the GM's 5etools books to download again (banner);
	// AutoRedownload is the banner's switch.
	StaleBooks     []compendium.Book
	AutoRedownload bool
	// Version and UpdateStatus fill the GM's home footer and feedback dialog; the status is the
	// server's update summary (empty off the server), UpdateDetail a problem's details.
	Version, UpdateStatus, UpdateDetail string
	// Display is the campaign's display pick, for the GM's pages of a campaign.
	Display DisplayView
}

// CampaignSwitch opens the same page in another campaign, or in all of them.
type CampaignSwitch struct {
	Campaigns []sqlc.Campaign
	// Base is the page's base address in a campaign (0: all of them).
	Base func(campaign int64) string
	// All names the page of every campaign.
	All string
	// Here is the page's path after its base, with its query.
	Here string
}

// WS is the websocket endpoint and the hub position the page was read at.
type WS struct {
	URL   string
	Epoch string
	Seq   uint64
}

func (l Layout) title() string {
	if l.Title == "" {
		return "GM Session Manager"
	}
	return l.Title + " · GM Session Manager"
}

// Page renders its body inside l's campaign, so compendium links stay in it.
func Page(l Layout) templ.Component {
	return templ.ComponentFunc(func(ctx context.Context, w io.Writer) error {
		if l.CampaignID != 0 {
			ctx = WithCampaign(ctx, l.CampaignID)
		}
		return page(l).Render(ctx, w)
	})
}
