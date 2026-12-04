package views

import (
	"fmt"
	"path/filepath"
	"strings"
	"time"

	"gm-session-manager/internal/route"
)

// FilesBase is the Files page of campaign (0: every campaign).
func FilesBase(campaign int64) string {
	if campaign == 0 {
		return route.Files
	}
	return route.Path(route.CampaignFiles, campaign)
}

// Tabs of the Files page.
const (
	FilesTabAll    = "all"
	FilesTabUnused = "unused"
)

// FilesView is the admin's list of attachments, newest first: the layout's
// campaign's, or every campaign's.
type FilesView struct {
	Files []FileRow
	// Tab is the tab to open (FilesTab*); "" is All.
	Tab string
}

// FileRow is one attachment. A private one (from a player's own block)
// shows neither its name nor its picture.
type FileRow struct {
	ID         int64
	Name       string
	CampaignID int64
	Campaign   string
	Size       int64
	CreatedAt  time.Time
	IsImage    bool
	Private    bool
	Uses       []FileUse
	// Fresh is an unused file uploaded a moment ago: the note edit using it
	// may still be on its way, so it cannot be deleted yet.
	Fresh bool
}

// Kinds of [FileUse].
const (
	FileUseNote  = "note"
	FileUseImage = "image"
)

// FileUse is a note or image that uses a file. A private use is a player's
// own block, shown without its note's title or a link.
type FileUse struct {
	Kind    string
	URL     string
	Label   string
	Private bool
}

func unusedFiles(files []FileRow) []FileRow {
	var idle []FileRow
	for _, f := range files {
		if len(f.Uses) == 0 && !f.Fresh {
			idle = append(idle, f)
		}
	}
	return idle
}

// filesByCampaign groups the files by campaign, in the order each first appears.
func filesByCampaign(files []FileRow) [][]FileRow {
	var groups [][]FileRow
	at := map[int64]int{}
	for _, f := range files {
		i, ok := at[f.CampaignID]
		if !ok {
			i = len(groups)
			at[f.CampaignID] = i
			groups = append(groups, nil)
		}
		groups[i] = append(groups[i], f)
	}
	return groups
}

// fileExt is a file name's extension in capitals, as "PDF".
func fileExt(name string) string {
	return strings.ToUpper(strings.TrimPrefix(filepath.Ext(name), "."))
}

func totalSize(files []FileRow) int64 {
	var n int64
	for _, f := range files {
		n += f.Size
	}
	return n
}

// fileSize is a byte count in B, KB, MB or GB (totals pass 1 GB). Each unit
// ends where its rounded figure would read 1024.
func fileSize(n int64) string {
	switch {
	case n < 1<<10:
		return fmt.Sprintf("%d B", n)
	case n < 1<<20-1<<9:
		return fmt.Sprintf("%.0f KB", float64(n)/(1<<10))
	case n < 1<<30-1<<20/20:
		return fmt.Sprintf("%.1f MB", float64(n)/(1<<20))
	}
	return fmt.Sprintf("%.1f GB", float64(n)/(1<<30))
}
