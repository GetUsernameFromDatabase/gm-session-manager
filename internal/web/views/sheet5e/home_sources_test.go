package sheet5e

import (
	"bytes"
	"context"
	"fmt"
	"net/url"
	"strings"
	"testing"

	"gm-session-manager/internal/web/views"
)

func TestHomeSourceMarks(t *testing.T) {
	t.Parallel()
	spells := []Option{
		{Slug: "a", Name: "Alpha", Source: "homebook"},
		{Slug: "b", Name: "Beta", Source: "tablebook"},
	}
	render := func(ctx context.Context) string {
		var buf bytes.Buffer
		if err := spellBoxes("spells", -1, spells, url.Values{}).Render(ctx, &buf); err != nil {
			t.Fatal(err)
		}
		return buf.String()
	}
	home := views.WithHomeSources(t.Context(), []string{"homebook"})
	if got := strings.Count(render(home), "Added at home"); got != 1 {
		t.Errorf("under a home set: %d marks, want 1 (only the home source's spell)", got)
	}
	if strings.Contains(render(t.Context()), "Added at home") {
		t.Error("without a home set (the table) nothing is marked")
	}

	labels := func(ctx context.Context) []string {
		var out []string
		for _, it := range optionItems(ctx, "none", spells, func(o Option) string { return o.Slug }) {
			out = append(out, fmt.Sprint(it.Label))
		}
		return out
	}
	if got := strings.Join(labels(home), "|"); got != "none|Alpha (added at home)|Beta" {
		t.Errorf("select labels %q", got)
	}
	if got := strings.Join(labels(t.Context()), "|"); got != "none|Alpha|Beta" {
		t.Errorf("select labels at the table %q", got)
	}
}
