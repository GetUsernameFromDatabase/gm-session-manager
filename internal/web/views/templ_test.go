package views

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	parser "github.com/a-h/templ/parser/v2"
)

// templ copies top-level Go into _templ.go, so it lives in <name>_view.go instead.
var goDecl = regexp.MustCompile(`^(type|const|var|func)\b`)

// templFiles lists our templates, the 5e package's included.
func templFiles(t *testing.T) []string {
	t.Helper()
	files, err := filepath.Glob("*.templ")
	if err != nil || len(files) == 0 {
		t.Fatalf("no .templ files: %v", err)
	}
	files5e, err := filepath.Glob("sheet5e/*.templ")
	if err != nil || len(files5e) == 0 {
		t.Fatalf("no sheet5e .templ files: %v", err)
	}
	return append(files, files5e...)
}

func TestTemplHasNoGoDecls(t *testing.T) {
	t.Parallel()
	for _, f := range templFiles(t) {
		b, err := os.ReadFile(f)
		if err != nil {
			t.Fatal(err)
		}
		for i, line := range strings.Split(string(b), "\n") {
			if goDecl.MatchString(line) {
				t.Errorf(
					"%s:%d: Go declaration belongs in %s_view.go (templ copies it into _templ.go): %s",
					f,
					i+1,
					strings.TrimSuffix(f, ".templ"),
					line,
				)
			}
		}
	}
}

var (
	formatCall = regexp.MustCompile(`\.Format\(`)
	// templ 0.3.1118 only; the check can go once templ fixes it.
	bareContinue = regexp.MustCompile(`^\s*continue\s*$`)
	morphCall    = regexp.MustCompile(`\b(inner|outer)Morph\b`)
)

// nativeAllowed lists native elements kept on purpose, as "file element#id".
var nativeAllowed = map[string]bool{
	// The Ctrl+K switcher holds only an input, nothing that portals to <body>.
	"layout.templ dialog#switcher": true,
}

// walkElements calls fn for every raw HTML element, inside if/for/switch/component children too.
func walkElements(nodes []parser.Node, fn func(*parser.Element)) {
	for _, n := range nodes {
		if e, ok := n.(*parser.Element); ok {
			fn(e)
		}
		if c, ok := n.(parser.CompositeNode); ok {
			walkElements(c.ChildNodes(), fn)
		}
	}
}

// attrs maps an element's attribute names (conditional ones flattened) to their source text.
func attrs(list []parser.Attribute, out map[string]string) map[string]string {
	if out == nil {
		out = map[string]string{}
	}
	for _, a := range list {
		var key parser.AttributeKey
		switch a := a.(type) {
		case *parser.ConstantAttribute:
			key = a.Key
		case *parser.BoolConstantAttribute:
			key = a.Key
		case *parser.ExpressionAttribute:
			key = a.Key
		case *parser.BoolExpressionAttribute:
			key = a.Key
		case *parser.ConditionalAttribute:
			attrs(a.Then, out)
			attrs(a.Else, out)
		}
		if key != nil {
			out[key.String()] = fmt.Sprint(a)
		}
	}
	return out
}

// checkTemplate returns one message per UI rule broken in a .templ or .js source.
// Each message carries the rule and its why, so no prose elsewhere has to.
func checkTemplate(name, src string) []string {
	var bad []string
	add := func(line int, msg string) { bad = append(bad, fmt.Sprintf("%s:%d: %s", name, line, msg)) }
	lines := strings.Split(src, "\n")

	for i, line := range lines {
		if morphCall.MatchString(line) {
			add(
				i+1,
				"innerMorph/outerMorph: live refetches swap outerHTML. Morph keeps elements but strips the "+
					"attributes our component scripts set at init, resets client-set open/data-open/"+
					"data-active and re-adds popover content moved to <body>; live.js keepState restores "+
					"state instead",
			)
		}
	}
	if strings.HasSuffix(name, ".js") {
		return bad
	}

	for i, line := range lines {
		if bareContinue.MatchString(line) {
			add(
				i+1,
				"bare continue: templ 0.3.1118 renders `continue` in a template loop as the text "+
					`"continue"; wrap the loop body in an if`,
			)
		}
	}

	tf, err := parser.ParseString(src)
	if err != nil {
		return append(bad, fmt.Sprintf("%s: templ parse error: %v", name, err))
	}
	timeLines := map[int]bool{}
	for _, n := range tf.Nodes {
		tpl, ok := n.(*parser.HTMLTemplate)
		if !ok {
			continue
		}
		walkElements(tpl.Children, func(e *parser.Element) {
			line := int(e.Range.From.Line) + 1
			a := attrs(e.Attributes, nil)
			if e.Name == "time" {
				for l := line; l <= int(e.Range.To.Line)+1; l++ {
					timeLines[l] = true
				}
			}
			switch e.Name {
			case "select", "dialog", "textarea":
				if !nativeAllowed[filepath.Base(name)+" "+e.Name+"#"+idValue(a["id"])] {
					add(
						line,
						"native <"+e.Name+">: use the shadcn-templ component (Select, Dialog, Textarea; "+
							"`go tool shadcn-templ add <name>` if missing). Its Select and popovers portal to "+
							"<body>, so they fail inside a native <dialog>",
					)
				}
			}
			if _, ok := a["data-command"]; ok && e.Name == "form" {
				_, hasPost := a["hx-post"]
				if _, hasID := a["id"]; !hasID || hasPost {
					add(
						line,
						"form[data-command] needs an id and no hx-post: command boxes are sent by app.js, "+
							"which empties the box on send, sends in order and restores a refused command; "+
							"hx-post and a success reset() would wipe the next command typed meanwhile",
					)
				}
			}
			if _, ok := a["data-busy"]; ok &&
				(e.Name != "form" || !strings.Contains(a["class"], "group/busy")) {
				add(
					line,
					"data-busy must sit on a <form> with class group/busy: app.js shows the busy "+
						"indicator only for form[data-busy], and @BusyIndicator inside needs the form's "+
						"group/busy class",
				)
			}
		})
	}
	for i, line := range lines {
		if formatCall.MatchString(line) && !timeLines[i+1] {
			add(
				i+1,
				".Format( in a template: use @localTime(t) (layout.templ); times are UTC in SQLite and "+
					"app.js localizes <time> elements",
			)
		}
	}
	return bad
}

// idValue pulls the constant value out of an `id="x"` attribute's source text.
func idValue(attr string) string {
	_, v, _ := strings.Cut(attr, "=")
	return strings.Trim(v, `"'`)
}

func TestCheckTemplate(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name string
		file string
		src  string
		want string // substring of a violation; empty means none
	}{
		{name: "native select fails", file: "a.templ", want: "native <select>",
			src: "package views\ntempl A() {\n\t<select></select>\n}\n"},
		{name: "native textarea in if fails", file: "a.templ", want: "native <textarea>",
			src: "package views\ntempl A(x bool) {\n\tif x {\n\t\t<textarea></textarea>\n\t}\n}\n"},
		{name: "native dialog fails", file: "a.templ", want: "native <dialog>",
			src: "package views\ntempl A() {\n\t<dialog id=\"other\"></dialog>\n}\n"},
		{name: "switcher dialog passes", file: "layout.templ", want: "",
			src: "package views\ntempl A() {\n\t<dialog id=\"switcher\"></dialog>\n}\n"},
		{name: "Format outside time fails", file: "a.templ", want: ".Format(",
			src: "package views\ntempl A(t time.Time) {\n\t<p>{ t.Format(\"x\") }</p>\n}\n"},
		{
			name: "Format in time passes",
			file: "a.templ",
			want: "",
			src:  "package views\ntempl A(t time.Time) {\n\t<time datetime={ t.Format(\"x\") }>\n\t\t{ t.Format(\"y\") }\n\t</time>\n}\n",
		},
		{
			name: "bare continue fails",
			file: "a.templ",
			want: "bare continue",
			src:  "package views\ntempl A(xs []int) {\n\tfor _, x := range xs {\n\t\tcontinue\n\t}\n}\n",
		},
		{
			name: "continue inside if passes",
			file: "a.templ",
			want: "",
			src:  "package views\ntempl A(xs []int) {\n\tfor _, x := range xs {\n\t\tif x > 0 {\n\t\t\t<p></p>\n\t\t}\n\t}\n}\n",
		},
		{
			name: "command form with hx-post fails",
			file: "a.templ",
			want: "form[data-command]",
			src:  "package views\ntempl A() {\n\t<form id=\"f\" data-command=\"/x\" hx-post=\"/x\"></form>\n}\n",
		},
		{name: "command form without id fails", file: "a.templ", want: "form[data-command]",
			src: "package views\ntempl A() {\n\t<form data-command=\"/x\"></form>\n}\n"},
		{name: "command form passes", file: "a.templ", want: "",
			src: "package views\ntempl A() {\n\t<form id=\"f\" data-command={ x }></form>\n}\n"},
		{name: "busy div fails", file: "a.templ", want: "data-busy must sit",
			src: "package views\ntempl A() {\n\t<div class=\"group/busy\" data-busy></div>\n}\n"},
		{
			name: "busy form without class fails (multiline)",
			file: "a.templ",
			want: "data-busy must sit",
			src:  "package views\ntempl A() {\n\t<form\n\t\tclass=\"x\"\n\t\tdata-busy\n\t></form>\n}\n",
		},
		{
			name: "busy form passes (multiline)",
			file: "a.templ",
			want: "",
			src:  "package views\ntempl A() {\n\t<form\n\t\tclass=\"group/busy x\"\n\t\tdata-busy\n\t></form>\n}\n",
		},
		{name: "outerMorph in js fails", file: "a.js", want: "innerMorph/outerMorph",
			src: "el.setAttribute('hx-swap', 'outerMorph');\n"},
		{name: "outerHTML in js passes", file: "a.js", want: "",
			src: "el.setAttribute('hx-swap', 'outerHTML');\n"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			got := checkTemplate(tc.file, tc.src)
			if tc.want == "" {
				if len(got) != 0 {
					t.Fatalf("want no violations, got %v", got)
				}
				return
			}
			if len(got) != 1 || !strings.Contains(got[0], tc.want) {
				t.Fatalf("want one violation containing %q, got %v", tc.want, got)
			}
		})
	}
}

func TestTemplatesFollowUIRules(t *testing.T) {
	t.Parallel()
	files := templFiles(t)
	js, err := filepath.Glob("../assets/js/*.js")
	if err != nil || len(js) == 0 {
		t.Fatalf("no js files: %v", err)
	}
	for _, f := range append(files, js...) {
		if strings.Contains(f, "shadcn-templ-") { // generated bundle
			continue
		}
		b, err := os.ReadFile(f)
		if err != nil {
			t.Fatal(err)
		}
		for _, msg := range checkTemplate(f, string(b)) {
			t.Error(msg)
		}
	}
}
