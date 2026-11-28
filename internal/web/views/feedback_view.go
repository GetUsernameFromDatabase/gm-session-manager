package views

import (
	"fmt"
	"net/url"

	"gm-session-manager/internal/route"
)

// FeedbackReportParam names the query or form value holding one report folder.
const FeedbackReportParam = "r"

// FeedbackBox is the GM home's feedback summary: where reports are saved and
// the unread folders it shows, which Download and Mark read act on.
type FeedbackBox struct {
	Path   string
	Unread []string
}

func (f FeedbackBox) confirm() string {
	return fmt.Sprintf("Delete these %d reports from the host? Download them first.", len(f.Unread))
}

func (f FeedbackBox) downloadURL() string {
	return route.FeedbackDownload + "?" + url.Values{FeedbackReportParam: f.Unread}.Encode()
}

// Report kinds: a person picks a bug or an idea; the server writes error
// reports itself for a 500.
const (
	FeedbackBug   = "bug"
	FeedbackIdea  = "idea"
	FeedbackError = "error"
)

// MaxScreenshots is how many pictures one report may carry.
const MaxScreenshots = 3

// Classes that show an element for one kind only, keyed on the form's
// checked kind, so switching keeps everything typed.
const (
	bugOnly  = "group-has-[[name=kind][value=idea]:checked]/feedback:hidden"
	ideaOnly = "hidden group-has-[[name=kind][value=idea]:checked]/feedback:inline"
)

const feedbackLabel = "Report a bug or suggest an idea"
