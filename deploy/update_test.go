package deploy

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// fakeDocker stands in for docker in update.sh. Each tag's image, the image the app runs and the
// tags live in files under $FAKE. The update's build is the image "built"; it starts unless
// $FAKE/bad exists, and then no container runs. It knows only the calls update.sh makes: any
// other goes to $FAKE/unhandled and fails, so the test notices when the script and the fake drift
// apart, also behind a || true.
const fakeDocker = `#!/bin/sh
s=$FAKE
call="docker $*"
unhandled() { echo "$call" >>"$s/unhandled"; exit 1; }
key() { printf '%s' "$1" | tr ':/' '__'; }
id() { cat "$s/tag.$(key "$1")" 2>/dev/null; }
case $1 in
compose)
	shift
	file=
	while :; do
		case $1 in
		-f) file=$2; shift 2 ;;
		--env-file) shift 2 ;;
		-*) unhandled ;;
		*) break ;;
		esac
	done
	if [ "$file" = - ]; then img=$(sed -n 's/^ *image: *//p'); else img=$(sed -n 's/^ *image: *//p' "$file"); fi
	case "$*" in
	"config --images") echo "$img" ;;
	"config -q") ;;
	stop) rm -f "$s/running" ;;
	"up -d")
		i=$(id "$img")
		[ -n "$i" ] || exit 1
		rm -f "$s/running"
		[ "$i" = built ] && [ -f "$s/bad" ] || echo "$i" >"$s/running"
		;;
	"ps -q app" | "ps -aq app") [ ! -f "$s/running" ] || echo cid ;;
	*) unhandled ;;
	esac
	;;
build)
	prev= tag= dest=
	for a; do
		[ "$prev" != -t ] || tag=$a
		case $a in type=local,dest=*) dest=${a#*dest=} ;; esac
		prev=$a
	done
	if [ -n "$dest" ]; then
		mkdir -p "$dest" && touch "$dest/app.zip"
	elif [ -n "$tag" ]; then
		echo built >"$s/tag.$(key "$tag")"
	else
		unhandled
	fi
	;;
tag) [ $# = 3 ] && i=$(id "$2") && [ -n "$i" ] && echo "$i" >"$s/tag.$(key "$3")" ;;
rmi) [ $# = 2 ] && rm "$s/tag.$(key "$2")" ;;
image)
	case "$2 $#" in
	"inspect 3") [ -n "$(id "$3")" ] ;;
	"prune 3") [ "$3" = -f ] || unhandled ;;
	*) unhandled ;;
	esac
	;;
inspect) [ "$3" = '{{.State.Running}}' ] || unhandled; [ ! -f "$s/running" ] || echo true ;;
logs) [ ! -f "$s/running" ] || echo listening ;;
*) unhandled ;;
esac
`

// An update deploys main's build, or rolls back to the deployed image when the build does not
// start, also when main renames the image: each commit's own compose.yaml names it.
func TestUpdateTagsAndRollsBack(t *testing.T) {
	t.Parallel()
	requireTools(t)
	for _, tc := range []struct {
		name     string
		newImage string // main's image name; the deployed one is gsm
		bad      bool   // main's build does not start
		status   string // the start of the update status's summary
		running  string // the image the app runs afterwards
		tags     map[string]string
	}{
		{
			name: "deployed", newImage: "gsm", status: "deployed", running: "built",
			tags: map[string]string{"gsm:current": "built", "gsm:prev": "old"},
		},
		{
			name: "rolled back", newImage: "gsm", bad: true, status: "rolled back", running: "old",
			tags: map[string]string{"gsm:current": "old"},
		},
		{
			name: "renamed", newImage: "gsm2", status: "deployed", running: "built",
			tags: map[string]string{"gsm2:current": "built", "gsm2:prev": "old", "gsm:current": ""},
		},
		{
			name: "renamed, rolled back", newImage: "gsm2", bad: true, status: "rolled back",
			running: "old", tags: map[string]string{"gsm:current": "old"},
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			tmp := t.TempDir()
			origin, clone := newCheckout(t, tmp, map[string]string{
				"backup.sh":    "exit 0\n", // no sqlite3 needed
				"compose.yaml": "services:\n  app:\n    image: gsm:current\n",
			})
			data := filepath.Join(clone, "data")
			writeFile(t, filepath.Join(data, "gm-session-manager.db"), "")
			writeFile(
				t,
				filepath.Join(data, "deployed-commit"),
				git(t, clone, "rev-parse", "HEAD"),
			)
			writeFile(t, filepath.Join(origin, "deploy", "compose.yaml"),
				"services:\n  app:\n    image: "+tc.newImage+":current\n")
			writeFile(t, filepath.Join(origin, "app.txt"), "main\n")
			commitAll(t, origin, "main")

			fake := filepath.Join(tmp, "fake")
			writeFile(t, filepath.Join(fake, "tag.gsm_current"), "old\n")
			writeFile(t, filepath.Join(fake, "running"), "old\n")
			if tc.bad {
				writeFile(t, filepath.Join(fake, "bad"), "")
			}
			writeStub(t, filepath.Join(tmp, "bin", "docker"), fakeDocker)
			// The health check waits 180 rounds of 1 s for a build that does not start: 2, no wait.
			writeStub(t, filepath.Join(tmp, "bin", "sleep"), "#!/bin/sh\nexit 0\n")
			writeStub(t, filepath.Join(tmp, "bin", "seq"), "#!/bin/sh\necho 1; echo 2\n")

			cmd := updateCmd(t, tmp, clone, []string{"FAKE=" + filepath.ToSlash(fake)})
			out, err := cmd.CombinedOutput()
			if (err != nil) != tc.bad {
				t.Fatalf("update.sh: %v\n%s", err, out)
			}
			// The summary line is "<date> <time> <status>".
			summary, _, _ := strings.Cut(readFile(t, filepath.Join(data, "update-status")), "\n")
			if !strings.Contains(summary, " "+tc.status) {
				t.Errorf("status = %q, want %q\n%s", summary, tc.status, out)
			}
			if got := readFile(t, filepath.Join(fake, "running")); got != tc.running {
				t.Errorf("running %q, want %q\n%s", got, tc.running, out)
			}
			for tag, want := range tc.tags {
				key := strings.NewReplacer(":", "_", "/", "_").Replace(tag)
				if got := readFile(t, filepath.Join(fake, "tag."+key)); got != want {
					t.Errorf("%s = %q, want %q", tag, got, want)
				}
			}
			if calls := readFile(t, filepath.Join(fake, "unhandled")); calls != "" {
				t.Errorf(
					"update.sh made docker calls fakeDocker does not know; add them:\n%s",
					calls,
				)
			}
		})
	}
}

// requireTools skips the test without the tools update.sh needs.
func requireTools(t *testing.T) {
	t.Helper()
	for _, tool := range []string{"bash", "git", "tar"} {
		if _, err := exec.LookPath(tool); err != nil {
			t.Skip(tool + " not installed")
		}
	}
}

// git runs git in dir and returns its trimmed output, failing the test on an error.
func git(t *testing.T, dir string, args ...string) string {
	t.Helper()
	cmd := exec.CommandContext(t.Context(), "git", args...)
	cmd.Dir = dir
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("git %v: %v\n%s", args, err, out)
	}
	return strings.TrimSpace(string(out))
}

func writeFile(t *testing.T, path, content string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o750); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
}

// writeStub writes an executable script: bash skips one without the exec bit on Linux.
func writeStub(t *testing.T, path, content string) {
	t.Helper()
	writeFile(t, path, content)
	//nolint:gosec // a test stub the shell must run
	if err := os.Chmod(path, 0o700); err != nil {
		t.Fatal(err)
	}
}

// readFile returns a file's trimmed content, "" when it is missing.
func readFile(t *testing.T, path string) string {
	t.Helper()
	b, err := os.ReadFile(path)
	if err != nil && !os.IsNotExist(err) {
		t.Fatal(err)
	}
	return strings.TrimSpace(string(b))
}

func commitAll(t *testing.T, dir, msg string) {
	t.Helper()
	git(t, dir, "add", "-A")
	git(t, dir, "-c", "user.name=test", "-c", "user.email=test@example.com",
		"commit", "-qm", msg)
}

// newCheckout commits this folder's update scripts, with files replaced or added under deploy/,
// to a new origin, and clones it as the server's checkout with a .env and data folder.
func newCheckout(t *testing.T, tmp string, files map[string]string) (origin, clone string) {
	t.Helper()
	origin, clone = filepath.Join(tmp, "origin"), filepath.Join(tmp, "clone")
	if err := os.MkdirAll(origin, 0o750); err != nil {
		t.Fatal(err)
	}
	git(t, origin, "init", "-q", "-b", "main")
	for _, f := range []string{"update.sh", "common.sh", "backup.sh"} {
		b, err := os.ReadFile(f)
		if err != nil {
			t.Fatal(err)
		}
		writeFile(t, filepath.Join(origin, "deploy", f), string(b))
	}
	for f, content := range files {
		writeFile(t, filepath.Join(origin, "deploy", f), content)
	}
	commitAll(t, origin, "checkout")
	git(t, tmp, "clone", "-q", origin, clone)
	writeFile(t, filepath.Join(clone, ".env"), "DATA_DIR=data\n")
	if err := os.Mkdir(filepath.Join(clone, "data"), 0o750); err != nil {
		t.Fatal(err)
	}
	return origin, clone
}

// updateCmd runs the checkout's update.sh with the stubs in tmp/bin first on PATH, the lock file in
// tmp, and env added.
func updateCmd(t *testing.T, tmp, clone string, env []string, args ...string) *exec.Cmd {
	t.Helper()
	cmd := exec.CommandContext(
		t.Context(),
		"bash",
		append([]string{"deploy/update.sh"}, args...)...)
	cmd.Dir = clone
	for _, kv := range os.Environ() {
		if !strings.HasPrefix(kv, "GSM_") && !strings.HasPrefix(kv, "ENV_FILE=") {
			cmd.Env = append(cmd.Env, kv)
		}
	}
	// A stub: Git Bash's flock cannot lock a descriptor. GSM_LOCKED shows the lock was taken once.
	bin := filepath.Join(tmp, "bin")
	writeStub(t, filepath.Join(bin, "flock"), "#!/bin/sh\nexit 0\n")
	cmd.Env = append(cmd.Env, env...)
	cmd.Env = append(cmd.Env,
		"LOCK_FILE="+filepath.Join(tmp, "lock"),
		"PATH="+bin+string(os.PathListSeparator)+os.Getenv("PATH"))
	return cmd
}
