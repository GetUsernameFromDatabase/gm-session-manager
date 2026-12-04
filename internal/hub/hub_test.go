package hub

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/coder/websocket"

	"gm-session-manager/internal/perm"
)

type fakeHandler struct{}

func (fakeHandler) Affects(string, []Topic) bool { return true }
func (fakeHandler) State(context.Context, *Client, string) (State, bool, error) {
	return State{}, true, nil
}
func (fakeHandler) CanSubscribe(context.Context, *Client, int64) bool { return true }

func drain(c *Client) []message {
	var out []message
	for {
		select {
		case m := <-c.out:
			out = append(out, m)
		default:
			return out
		}
	}
}

func topicIDs(m message) []int64 {
	var ids []int64
	for _, t := range m.topics {
		ids = append(ids, t.ID)
	}
	slices.Sort(ids)
	return ids
}

func TestCatchUp(t *testing.T) {
	ch := func(id int64) Topic { return Topic{Kind: TopicCharacter, ID: id} }
	tests := []struct {
		name string
		// publish runs before the client says hello.
		publish    func(h *Hub)
		helloEpoch func(h *Hub) string
		helloSeq   uint64
		wantReload bool
		wantTopics []int64
	}{
		{
			name:       "fresh page, nothing missed",
			publish:    func(*Hub) {},
			helloEpoch: func(h *Hub) string { return h.epoch },
			wantTopics: nil,
		},
		{
			name: "missed events in this campaign only, deduplicated",
			publish: func(h *Hub) {
				h.Publish(1, ch(10))
				h.Publish(2, ch(20)) // other campaign
				h.Publish(1, ch(11), ch(10))
			},
			helloEpoch: func(h *Hub) string { return h.epoch },
			wantTopics: []int64{10, 11},
		},
		{
			name: "only events after the client's seq",
			publish: func(h *Hub) {
				h.Publish(1, ch(10))
				h.Publish(1, ch(11))
			},
			helloEpoch: func(h *Hub) string { return h.epoch },
			helloSeq:   1,
			wantTopics: []int64{11},
		},
		{
			name:       "host restarted",
			publish:    func(*Hub) {},
			helloEpoch: func(*Hub) string { return "old-epoch" },
			wantReload: true,
		},
		{
			name: "gap older than the ring",
			publish: func(h *Hub) {
				for i := range ringSize + 5 {
					h.Publish(1, ch(int64(i)))
				}
			},
			helloEpoch: func(h *Hub) string { return h.epoch },
			helloSeq:   1,
			wantReload: true,
		},
		{
			name:       "seq from the future",
			publish:    func(*Hub) {},
			helloEpoch: func(h *Hub) string { return h.epoch },
			helloSeq:   99,
			wantReload: true,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			h := New(fakeHandler{})
			c := NewClient(1, perm.GM, 0, "test")
			h.register(c)
			tt.publish(h)
			if got := drain(c); len(got) != 0 {
				t.Fatalf("unsynced client received %d messages", len(got))
			}

			h.sync(c, tt.helloEpoch(h), tt.helloSeq, true)
			msgs := drain(c)
			if len(msgs) != 1 {
				t.Fatalf("got %d messages, want 1", len(msgs))
			}
			if gotReload := msgs[0].control == MsgReload; gotReload != tt.wantReload {
				t.Fatalf("reload = %v, want %v", gotReload, tt.wantReload)
			}
			if !tt.wantReload {
				if ids := topicIDs(msgs[0]); !slices.Equal(ids, tt.wantTopics) {
					t.Errorf("topics %v, want %v", ids, tt.wantTopics)
				}
				_, seq := h.Position()
				if msgs[0].seq != seq {
					t.Errorf("position %d, want %d", msgs[0].seq, seq)
				}
			}

			// Once synced, live events arrive directly.
			h.Publish(1, ch(42))
			if live := drain(c); len(live) != 1 || topicIDs(live[0])[0] != 42 {
				t.Errorf("live delivery: %+v", live)
			}
		})
	}
}

func TestCloseSessionAndCharacter(t *testing.T) {
	h := New(fakeHandler{})
	alice := NewClient(1, perm.Player(7), 100, "phone")
	bob := NewClient(1, perm.Player(8), 200, "tablet")
	gm := NewClient(1, perm.GM, 0, "pc")
	all := []*Client{alice, bob, gm}
	for _, c := range all {
		h.register(c)
	}
	for _, c := range all {
		h.sync(c, h.epoch, 0, true)
		drain(c) // catch-up, including the device announcements
	}

	h.CloseSession(100)
	if m := drain(alice); len(m) != 1 || m[0].control != MsgReload || !m[0].close {
		t.Errorf("alice: %+v", m)
	}
	if len(drain(bob))+len(drain(gm)) != 0 {
		t.Error("kick reached other devices")
	}
	h.CloseSession(0) // localhost admin has no session; must not match it
	if len(drain(gm)) != 0 {
		t.Error("session 0 matched the localhost admin")
	}
	h.CloseCharacter(8)
	if m := drain(bob); len(m) != 1 || !m[0].close {
		t.Errorf("bob: %+v", m)
	}
}

// TestPendingNewCharacter: a request that brings a file is never approved by
// Decide, only by adding its character; denying works either way.
func TestPendingNewCharacter(t *testing.T) {
	h := New(fakeHandler{})
	p, _ := h.AddPending(
		Pending{CampaignID: 1, Kind: PendingNewCharacter, Name: "Bryn", FileID: "f1"},
	)
	if h.Decide(1, p.ID, true) {
		t.Error("Decide approved a new-character request")
	}
	if h.ApproveNewCharacter(2, "f1", 9) || h.ApproveNewCharacter(1, "other", 9) {
		t.Error("approved another campaign's or file's request")
	}
	if !h.FileRequestWaiting(1, "f1") || h.FileRequestWaiting(2, "f1") ||
		h.FileRequestWaiting(1, "other") {
		t.Error("FileRequestWaiting does not find only the waiting request of the file")
	}
	if !h.ApproveNewCharacter(1, "f1", 9) {
		t.Fatal("not approved")
	}
	if h.ApproveNewCharacter(1, "f1", 9) || h.FileRequestWaiting(1, "f1") {
		t.Error("approved twice, or still waiting once approved")
	}
	got, ok := h.TakeApproved(p.Secret)
	if !ok || got.CharacterID != 9 {
		t.Errorf("redeemed %+v, %v", got, ok)
	}

	q, _ := h.AddPending(Pending{CampaignID: 1, Kind: PendingNewCharacter, FileID: "f2"})
	if !h.DenyFile(1, "f2") || h.DenyFile(1, "f2") {
		t.Error("deny by file must work once")
	}
	if _, ok := h.TakeApproved(q.Secret); ok {
		t.Error("a denied request was redeemed")
	}
}

func TestPendingFlow(t *testing.T) {
	h := New(fakeHandler{})
	p, _ := h.AddPending(
		Pending{
			CampaignID:   1,
			CampaignName: "Camp",
			Kind:         PendingClaim,
			CharacterID:  5,
			Name:         "Alice",
		},
	)
	visitor := NewClient(1, perm.Viewer{}, 0, "phone")
	pp, ok := h.PendingBySecret(p.Secret)
	if !ok {
		t.Fatal("request not found by secret")
	}
	visitor.Pending = pp
	h.register(visitor)

	if got := h.PendingList(1); len(got) != 1 || got[0].ID != p.ID {
		t.Fatalf("list %+v", got)
	}
	if len(h.PendingList(2)) != 0 {
		t.Error("request listed in another campaign")
	}
	if _, ok := h.TakeApproved(p.Secret); ok {
		t.Error("redeemed before approval")
	}
	if h.Decide(2, p.ID, true) {
		t.Error("approved from another campaign")
	}
	if !h.Decide(1, p.ID, true) {
		t.Fatal("approve failed")
	}
	if h.Decide(1, p.ID, false) {
		t.Error("decided twice")
	}
	if len(h.PendingList(1)) != 0 {
		t.Error("approved request still listed as waiting")
	}
	if _, ok := h.TakeApproved("wrong"); ok {
		t.Error("redeemed with the wrong secret")
	}
	got, ok := h.TakeApproved(p.Secret)
	if !ok || got.CharacterID != 5 {
		t.Fatalf("redeem: %+v %v", got, ok)
	}
	if _, ok := h.TakeApproved(p.Secret); ok {
		t.Error("redeemed twice")
	}
}

func TestDisconnectDropsRequest(t *testing.T) {
	h := New(fakeHandler{})
	p, _ := h.AddPending(
		Pending{CampaignID: 1, CampaignName: "Camp", Kind: PendingCreate, Name: "Newbie"},
	)
	visitor := NewClient(1, perm.Viewer{}, 0, "phone")
	visitor.Pending, _ = h.PendingBySecret(p.Secret)
	h.register(visitor)
	h.unregister(visitor)
	if len(h.PendingList(1)) != 0 {
		t.Error("request survived its connection")
	}
}

// TestApprovedSurvivesDisconnect keeps an approved request for a phone that
// slept before redeeming, until [approvedTimeout].
func TestApprovedSurvivesDisconnect(t *testing.T) {
	h := New(fakeHandler{})
	p, _ := h.AddPending(Pending{CampaignID: 1, Kind: PendingCreate, Name: "Newbie"})
	visitor := NewClient(1, perm.Viewer{}, 0, "phone")
	visitor.Pending, _ = h.PendingBySecret(p.Secret)
	h.register(visitor)
	h.Decide(1, p.ID, true)
	h.unregister(visitor)
	if _, ok := h.TakeApproved(p.Secret); !ok {
		t.Fatal("approved request lost with its connection")
	}

	old, _ := h.AddPending(Pending{CampaignID: 1, Kind: PendingCreate, Name: "Late"})
	h.Decide(1, old.ID, true)
	h.mu.Lock()
	h.pending[old.ID].decided = time.Now().Add(-2 * approvedTimeout)
	h.mu.Unlock()
	// No other join or GM page swept it: redeeming checks the age itself.
	if _, ok := h.TakeApproved(old.Secret); ok {
		t.Error("approved request outlived approvedTimeout")
	}
}

func TestPendingCapPerAddr(t *testing.T) {
	h := New(fakeHandler{})
	for i := range MaxPendingPerAddr {
		if _, ok := h.AddPending(
			Pending{CampaignID: 1, Kind: PendingCreate, Name: "N", Addr: "10.0.0.5"},
		); !ok {
			t.Fatalf("request %d refused", i)
		}
	}
	if _, ok := h.AddPending(
		Pending{CampaignID: 1, Kind: PendingCreate, Name: "N", Addr: "10.0.0.5"},
	); ok {
		t.Fatal("request over the per-address cap accepted")
	}
	if _, ok := h.AddPending(
		Pending{CampaignID: 1, Kind: PendingCreate, Name: "N", Addr: "10.0.0.6"},
	); !ok {
		t.Fatal("another address refused")
	}
}

func TestDeviceAnnouncements(t *testing.T) {
	h := New(fakeHandler{})
	h.grace = 50 * time.Millisecond
	gm := NewClient(1, perm.GM, 0, "pc")
	h.register(gm)
	h.sync(gm, h.epoch, 0, true)
	drain(gm)
	listed := func() bool {
		return slices.ContainsFunc(
			h.Connected(1),
			func(ci ClientInfo) bool { return ci.SessionID == 100 },
		)
	}

	phone := NewClient(1, perm.Player(7), 100, "phone")
	h.register(phone)
	if m := drain(gm); len(m) != 1 || m[0].topics[0].Kind != TopicCampaign {
		t.Errorf("connect not announced: %+v", m)
	}

	// A page load: the socket closes and the next page's opens within grace.
	h.unregister(phone)
	if m := drain(gm); len(m) != 0 || !listed() {
		t.Errorf("leaving announced at once (%+v) or unlisted (%v)", m, !listed())
	}
	phone = NewClient(1, perm.Player(7), 100, "phone")
	h.register(phone)
	drain(gm)
	time.Sleep(2 * h.grace)
	if m := drain(gm); len(m) != 0 {
		t.Errorf("a page load announced a departure: %+v", m)
	}

	// Really gone: announced once grace ends, and no longer listed.
	h.unregister(phone)
	time.Sleep(2 * h.grace)
	if m := drain(gm); len(m) != 1 || listed() {
		t.Errorf("departure: messages %+v, still listed %v", m, listed())
	}
	visitor := NewClient(1, perm.Viewer{}, 0, "phone")
	h.register(visitor)
	if m := drain(gm); len(m) != 0 {
		t.Errorf("visitor announced as a device: %+v", m)
	}
}

func TestCompendiumReachesEveryCampaign(t *testing.T) {
	h := New(fakeHandler{})
	gm := NewClient(1, perm.GM, 0, "pc")
	player := NewClient(2, perm.Player(7), 100, "phone")
	for _, c := range []*Client{gm, player} {
		h.register(c)
		h.sync(c, h.epoch, 0, true)
		drain(c)
	}
	h.Publish(0, Topic{Kind: TopicCompendium})
	for name, c := range map[string]*Client{"gm": gm, "player": player} {
		if m := drain(c); len(m) != 1 || m[0].topics[0].Kind != TopicCompendium {
			t.Errorf("%s: %+v", name, m)
		}
	}
}

// The import's progress reaches whoever may add sources: the GM and the home
// player, not a player at the table.
func TestImportReachesWhoAddsSources(t *testing.T) {
	h := New(fakeHandler{})
	clients := map[string]*Client{
		"gm":     NewClient(1, perm.GM, 0, "pc"),
		"home":   NewClient(2, perm.Viewer{CharacterID: 7, AtHome: true}, 100, "pc"),
		"player": NewClient(3, perm.Player(8), 101, "phone"),
	}
	for _, c := range clients {
		h.register(c)
		h.sync(c, h.epoch, 0, true)
		drain(c)
	}
	h.Publish(0, Topic{Kind: TopicImport})
	for name, want := range map[string]int{"gm": 1, "home": 1, "player": 0} {
		if m := drain(clients[name]); len(m) != want {
			t.Errorf("%s got %d messages, want %d: %+v", name, len(m), want, m)
		}
	}
}

func TestDMGetsEveryCampaignsRequests(t *testing.T) {
	h := New(fakeHandler{})
	gm := NewClient(2, perm.GM, 0, "pc")
	player := NewClient(2, perm.Player(7), 100, "phone")
	for _, c := range []*Client{gm, player} {
		h.register(c)
		h.sync(c, h.epoch, 0, true)
	}
	drain(gm)
	drain(player)
	h.AddPending(Pending{CampaignID: 1, CampaignName: "Camp", Kind: PendingCreate, Name: "Newbie"})
	if m := drain(gm); len(m) != 1 || m[0].topics[0].Kind != TopicPending {
		t.Errorf("gm: %+v", m)
	}
	if m := drain(player); len(m) != 0 {
		t.Errorf("player in another campaign: %+v", m)
	}

	// A GM page loaded before the request catches up on it.
	late := NewClient(0, perm.GM, 0, "pc")
	h.register(late)
	h.sync(late, h.epoch, 0, true)
	if m := drain(late); len(m) != 1 || len(m[0].topics) != 1 {
		t.Errorf("catch-up: %+v", m)
	}
}

func TestLateHelloCatchesUp(t *testing.T) {
	ch := func(id int64) Topic { return Topic{Kind: TopicCharacter, ID: id} }
	h := New(fakeHandler{})
	c := NewClient(1, perm.GM, 0, "test")
	h.register(c)
	_, rendered := h.Position()
	h.Publish(1, ch(10)) // after the page rendered, before any hello

	// The hello timeout syncs from now on, without views.
	epoch, seq := h.Position()
	h.sync(c, epoch, seq, false)
	h.sync(c, epoch, seq, false) // a second timeout sync is a no-op
	if m := drain(c); len(m) != 1 || len(m[0].topics) != 0 {
		t.Fatalf("timeout sync: %+v", m)
	}

	// The late real hello still catches up from the page's position.
	h.sync(c, epoch, rendered, true)
	if m := drain(c); len(m) != 1 || !m[0].hello || !slices.Equal(topicIDs(m[0]), []int64{10}) {
		t.Errorf("late hello: %+v", m)
	}
	h.sync(c, epoch, rendered, true)
	if m := drain(c); len(m) != 0 {
		t.Errorf("second hello: %+v", m)
	}
}

type countingHandler struct {
	fakeHandler
	n atomic.Int64
}

func (h *countingHandler) CanSubscribe(context.Context, *Client, int64) bool {
	h.n.Add(1)
	return true
}

// One sub message may not make the server check an unbounded list of blocks.
func TestSubCapsBlocks(t *testing.T) {
	ch := &countingHandler{}
	h := New(ch)
	c := NewClient(1, perm.Viewer{}, 1, "")
	srv := httptest.NewServer(
		http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { h.Serve(w, r, c) }),
	)
	t.Cleanup(srv.Close)
	//nolint:bodyclose // the library owns the upgraded body
	conn, _, err := websocket.Dial(t.Context(), "ws"+strings.TrimPrefix(srv.URL, "http"), nil)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = conn.CloseNow() }()
	ids := make([]int64, maxSubBlocks+1)
	for i := range ids {
		ids[i] = int64(i + 1)
	}
	// A one-id sub after it marks when the long one is done: messages run in order.
	for _, blocks := range [][]int64{ids, {9999}} {
		msg, _ := json.Marshal(clientMessage{Type: MsgSub, Blocks: blocks})
		if err := conn.Write(t.Context(), websocket.MessageText, msg); err != nil {
			t.Fatal(err)
		}
	}
	for deadline := time.Now().Add(5 * time.Second); ch.n.Load() < maxSubBlocks+1 && time.Now().Before(deadline); {
		time.Sleep(10 * time.Millisecond)
	}
	if got := ch.n.Load(); got != maxSubBlocks+1 {
		t.Errorf("CanSubscribe called %d times, want %d (capped sub + marker)", got, maxSubBlocks+1)
	}
}

func TestPendingCapHostWide(t *testing.T) {
	h := New(fakeHandler{})
	var first Pending
	for i := range MaxPending {
		p, ok := h.AddPending(Pending{CampaignID: int64(i%3 + 1), Kind: PendingCreate, Name: "N"})
		if !ok {
			t.Fatalf("request %d refused", i)
		}
		if i == 0 {
			first = p
		}
	}
	if _, ok := h.AddPending(Pending{CampaignID: 9, Kind: PendingCreate, Name: "N"}); ok {
		t.Fatal("request over the cap accepted")
	}
	h.mu.Lock()
	h.pending[first.ID].Created = time.Now().Add(-2 * attachTimeout)
	h.mu.Unlock()
	last, ok := h.AddPending(Pending{CampaignID: 9, Kind: PendingCreate, Name: "N"})
	if !ok {
		t.Fatal("stale request still counted")
	}
	// A denied visitor may keep the waiting page open; the GM has cleared it.
	h.Decide(last.CampaignID, last.ID, false)
	if _, ok := h.AddPending(Pending{CampaignID: 9, Kind: PendingCreate, Name: "N"}); !ok {
		t.Fatal("denied request still counted")
	}
}
