package deploy

import (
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
	requireTools(t)
	tmp := t.TempDir()
	origin, clone := newCheckout(t, tmp, nil)
	writeFile(t, filepath.Join(origin, "deploy", "update.sh"), newScript)
	commitAll(t, origin, "main")

	out, err := updateCmd(t, tmp, clone, nil, "--nightly", "--accept-foo").CombinedOutput()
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
