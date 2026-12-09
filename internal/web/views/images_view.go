package views

import (
	"fmt"
	"net/url"
	"slices"

	"gm-session-manager/internal/db/sqlc"
	"gm-session-manager/internal/route"
	"gm-session-manager/internal/web/components/combobox"
	selectcomp "gm-session-manager/internal/web/components/select"

	"github.com/a-h/templ"
)

// ImageItem is one image as a page shows it. Players get only ID, Name
// and Src; the handlers leave the rest empty for them.
type ImageItem struct {
	ID          int64
	Name        string
	Category    string
	Description string
	// URL is the external link (empty for uploads), for the edit form.
	URL string
	// Version names the link or file, so Src changes with it and browsers
	// may cache it for good.
	Version string
	// Seen marks an image some player can see (the GM's list only).
	Seen bool
}

// Src is where browsers load the image: the authorized handler, which
// serves an upload or redirects to the external link.
func (i ImageItem) Src() string {
	if i.Version == "" {
		return ImageSrc(i.ID)
	}
	return ImageSrc(i.ID) + "?v=" + i.Version
}

// ImageSrc is the authorized URL of image id.
func ImageSrc(id int64) string { return route.Path(route.ImageFile, id) }

// DisplayURL is the display window of a campaign.
func DisplayURL(campaignID int64) string { return route.Path(route.CampaignDisplay, campaignID) }

// DisplaySrc is the public picture of a campaign's display for the pick
// that key names (a version of it, so a new pick is a new URL).
func DisplaySrc(campaignID int64, key string) string {
	return route.Path(route.CampaignDisplayPicture, campaignID) + "?v=" + url.QueryEscape(key)
}

// JoinQRSrc is the join QR code image for a campaign, or for the campaign
// list when campaignID is 0. The query name matches web's queryCampaign.
func JoinQRSrc(campaignID int64) string {
	if campaignID == 0 {
		return route.JoinQR
	}
	return fmt.Sprintf("%s?campaign=%d", route.JoinQR, campaignID)
}

// ImagesView is the GM's image picker.
type ImagesView struct {
	CampaignID int64
	Query      string
	CategoryID int64
	Categories []sqlc.ImageCategory
	Images     []ImageItem
	// Imported is how many images an import just added (shown once).
	Imported int
}

// ImageResultsID is the element htmx swaps when searching or filtering.
const ImageResultsID = "image-results"

func categoryFilterItems(cats []sqlc.ImageCategory) []selectcomp.ItemData {
	items := []selectcomp.ItemData{{Value: "0", Label: "All categories"}}
	return append(
		items,
		SelectItems(
			cats,
			func(c sqlc.ImageCategory) string { return fmt.Sprint(c.ID) },
			func(c sqlc.ImageCategory) string { return c.Name },
		)...)
}

// showPressed marks a show button while its image is on the display.
const showPressed = "aria-pressed:bg-primary aria-pressed:text-primary-foreground"

// showAttrs make a button put pick (a [DisplayView.Pick]) on the display
// window (app.js presses it while that pick is shown).
func showAttrs(pick string) templ.Attributes {
	return templ.Attributes{
		"data-show":     pick,
		AttrAriaPressed: AriaFalse,
	}
}

// The kinds of picture the display window shows: a [DisplayView.Pick] is
// "kind:id", or just [DisplayJoin].
const (
	DisplayImage      = "image"      // a campaign image
	DisplayAttachment = "attachment" // a picture attached in notes
	DisplayJoin       = "join"       // the campaign's join QR
)

// ImagePick is the [DisplayView.Pick] of image id.
func ImagePick(id int64) string { return fmt.Sprintf("%s:%d", DisplayImage, id) }

// DisplayView is a campaign's display window: what the GM picked, resolved.
// Anyone may see it: showing a picture there reveals it to the table.
type DisplayView struct {
	CampaignID int64
	// Campaign is the campaign's name, shown while nothing is picked.
	Campaign string
	// Pick is "image:12", "attachment:5", "join" or "" for nothing.
	Pick string
	// Src is the public picture URL, versioned by the pick; "" for nothing.
	Src string
	// Name is the picture's name, its alt text.
	Name string
}

// ImageView is one image page: the GM's editor or a player's view.
type ImageView struct {
	CampaignID int64
	Image      ImageItem
	IsGM       bool
	Categories []sqlc.ImageCategory
	Backlinks  []sqlc.ListBacklinksRow
	// EntityLinks are the NPCs whose fields link the image.
	EntityLinks []sqlc.ListEntityFieldBacklinksRow
	// NPCs or Characters wear the image as a look (never both); the choices
	// are who else it may be given to.
	NPCs             []sqlc.ListImageEntitiesRow
	NPCChoices       []sqlc.Entity
	Characters       []sqlc.ListImageCharactersRow
	CharacterChoices []sqlc.Character
	// SeenBy names the characters who can see the image; SeenByAll is set
	// when that is every character of the campaign.
	SeenBy    []string
	SeenByAll bool
}

func imageAction(v ImageView) string {
	if v.Image.ID == 0 {
		return route.Path(route.CampaignImages, v.CampaignID)
	}
	return route.Path(route.Image, v.Image.ID)
}

// ComboEmptyHidden hides a combobox popup with nothing to show (no items, no
// create button), which would otherwise be a bare ring around the input.
// invisible, not hidden, so its close transition still ends.
const ComboEmptyHidden = "data-empty:has-[[data-combobox-create][hidden]]:invisible"

// SourceField is a choice between a link and an upload, as tabs; app.js
// submits only the active tab's input.
type SourceField struct {
	ID, Label, URL, Placeholder, Accept, FileHint string
	// Upload opens the upload tab.
	Upload bool
}

// ComboItems are a combobox's labels for names, plus value when it has no
// item of its own (a custom species, say) so the input still shows it.
func ComboItems(value string, names []string) []combobox.ItemData {
	items := make([]combobox.ItemData, 0, len(names)+1)
	for _, n := range names {
		items = append(items, combobox.ItemData{Value: n, Label: n})
	}
	if value != "" && !slices.Contains(names, value) {
		items = append(items, combobox.ItemData{Value: value, Label: value})
	}
	return items
}
