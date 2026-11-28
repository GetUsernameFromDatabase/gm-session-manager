package deploy

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// newScript replaces update.sh on main: it reports how the handover started it, before any Docker
// call. Sourcing common.sh checks that the copy finds the checkout's .env and data folder.
const newScript = `here=$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)
die() { echo "die: $*"; exit 1; }
. "$here/common.sh"
echo "here=$here data=$data locked=${GSM_LOCKED:-} reexec=${GSM_REEXEC:-} args=$*"
`

// When main's deploy/ differs from the checkout's, update.sh runs main's copy with the lock held,
// the flags passed on, and the checkout as REPO.
func TestUpdateHandsOverToMain(t *testing.T) {
	for _, tool := range []string{"bash", "git", "tar"} {
		if _, err := exec.LookPath(tool); err != nil {
			t.Skip(tool + " not installed")
		}
	}
	tmp := t.TempDir()
	origin, clone := filepath.Join(tmp, "origin"), filepath.Join(tmp, "clone")
	run := func(dir, name string, args ...string) {
		t.Helper()
		cmd := exec.CommandContext(t.Context(), name, args...)
		cmd.Dir = dir
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("%s %v: %v\n%s", name, args, err, out)
		}
	}
	write := func(path, content string) {
		t.Helper()
		if err := os.MkdirAll(filepath.Dir(path), 0o750); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	commit := func(msg string) {
		t.Helper()
		run(origin, "git", "add", "-A")
		run(origin, "git", "-c", "user.name=test", "-c", "user.email=test@example.com",
			"commit", "-qm", msg)
	}

	if err := os.MkdirAll(origin, 0o750); err != nil {
		t.Fatal(err)
	}
	run(origin, "git", "init", "-q", "-b", "main")
	for _, f := range []string{"update.sh", "common.sh", "backup.sh"} {
		b, err := os.ReadFile(f)
		if err != nil {
			t.Fatal(err)
		}
		write(filepath.Join(origin, "deploy", f), string(b))
	}
	commit("checkout")
	run(tmp, "git", "clone", "-q", origin, clone)
	write(filepath.Join(clone, ".env"), "DATA_DIR=data\n")
	if err := os.Mkdir(filepath.Join(clone, "data"), 0o750); err != nil {
		t.Fatal(err)
	}
	write(filepath.Join(origin, "deploy", "update.sh"), newScript)
	commit("main")

	cmd := exec.CommandContext(t.Context(), "bash", "deploy/update.sh", "--nightly", "--accept-foo")
	cmd.Dir = clone
	for _, kv := range os.Environ() {
		if !strings.HasPrefix(kv, "GSM_") && !strings.HasPrefix(kv, "ENV_FILE=") {
			cmd.Env = append(cmd.Env, kv)
		}
	}
	// A stub: Git Bash's flock cannot lock a descriptor. GSM_LOCKED shows the lock was taken once.
	bin := filepath.Join(tmp, "bin")
	write(filepath.Join(bin, "flock"), "#!/bin/sh\nexit 0\n")
	cmd.Env = append(cmd.Env,
		"LOCK_FILE="+filepath.Join(tmp, "lock"),
		"PATH="+bin+string(os.PathListSeparator)+os.Getenv("PATH"))
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("update.sh: %v\n%s", err, out)
	}
	for _, want := range []string{
		"/clone/build/update-script/deploy data=",
		"/clone/data locked=1 reexec=1 args=--nightly --accept-foo",
	} {
		if !strings.Contains(string(out), want) {
			t.Errorf("output lacks %q:\n%s", want, out)
		}
	}
}
