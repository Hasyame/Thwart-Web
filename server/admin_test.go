package main

import (
	"context"
	"encoding/json"
	"net/http"
	"reflect"
	"strings"
	"testing"
	"time"
)

const adminPassword = "correct horse battery"

func TestAdminOverviewIsRefusedToEveryoneElse(t *testing.T) {
	s := newTestServer(t)
	owner := register(t, s, "Hasyame", adminPassword).str("token")
	other := register(t, s, "someone", adminPassword).str("token")

	// Nobody is an administrator until the flag names them.
	if res := call(t, s, "GET", "/v1/admin/overview", owner, nil); res.status != http.StatusNotFound || res.code() != "not_found" {
		t.Fatalf("no -admin: status %d code %q, want 404 not_found", res.status, res.code())
	}

	s.SetAdmins("Hasyame")

	if res := call(t, s, "GET", "/v1/admin/overview", "", nil); res.status != http.StatusUnauthorized {
		t.Fatalf("no token: status %d, want 401", res.status)
	}
	if res := call(t, s, "GET", "/v1/admin/overview", "tw_live_not-a-token", nil); res.status != http.StatusUnauthorized {
		t.Fatalf("bad token: status %d, want 401", res.status)
	}
	// Indistinguishable from a route that does not exist.
	if res := call(t, s, "GET", "/v1/admin/overview", other, nil); res.status != http.StatusNotFound || res.code() != "not_found" {
		t.Fatalf("non-admin: status %d code %q, want 404 not_found", res.status, res.code())
	}
	if res := call(t, s, "GET", "/v1/admin/overview", owner, nil); res.status != http.StatusOK {
		t.Fatalf("admin: status %d, body %v", res.status, res.body)
	}
	// Read-only: nothing else is routed under it.
	if res := call(t, s, "DELETE", "/v1/admin/overview", owner, nil); res.status == http.StatusOK {
		t.Fatalf("DELETE was accepted")
	}
}

func TestAdminHandlesAreCaseInsensitive(t *testing.T) {
	s := newTestServer(t)
	token := register(t, s, "hasyame", adminPassword).str("token")
	s.SetAdmins("  HASYAME , ")
	if res := call(t, s, "GET", "/v1/admin/overview", token, nil); res.status != http.StatusOK {
		t.Fatalf("status %d, want 200", res.status)
	}
}

func TestSetAdminsIgnoresBlankEntries(t *testing.T) {
	s := newTestServer(t)
	if got := s.SetAdmins(" a, ,B ,"); !reflect.DeepEqual(got, []string{"a", "B"}) {
		t.Fatalf("SetAdmins = %q", got)
	}
	if got := s.SetAdmins(""); len(got) != 0 || len(s.admins) != 0 {
		t.Fatalf("empty flag named %q", got)
	}
}

func TestAdminOverviewFigures(t *testing.T) {
	s := newTestServer(t)
	s.SetAdmins("Hasyame")
	ctx := context.Background()
	now := time.Now()

	owner := register(t, s, "Hasyame", adminPassword).str("token")
	register(t, s, "recent", adminPassword)
	register(t, s, "liveprobe-a", adminPassword)
	gone := register(t, s, "gone", adminPassword).str("token")
	old := register(t, s, "old", adminPassword)

	// "old" joined two months ago and was last seen forty days ago: counted,
	// but in no activity window and in neither "new" figure.
	setAccountTimes(t, s, "old", now.AddDate(0, -2, 0), now.Add(-40*24*time.Hour))
	_ = old

	// "gone" signed out everywhere: still an account, with no last activity.
	if res := call(t, s, "DELETE", "/v1/auth/devices/"+deviceIDOf(t, s, gone), gone, nil); res.status != http.StatusOK {
		t.Fatalf("revoke: status %d", res.status)
	}

	// An address awaiting confirmation, the way an instance with mail makes one.
	if err := s.store.CreateAccount(ctx, Account{
		ID: "pending-id", Handle: "pending", Email: "pending@example.test",
		PasswordHash: "x", RecoveryHash: "x", RecoveryIssuedAt: now, CreatedAt: now,
	}); err != nil {
		t.Fatalf("create pending: %v", err)
	}

	res := call(t, s, "GET", "/v1/admin/overview", owner, nil)
	if res.status != http.StatusOK {
		t.Fatalf("status %d, body %v", res.status, res.body)
	}

	var body struct {
		GeneratedAt string       `json:"generatedAt"`
		Figures     adminFigures `json:"figures"`
		Accounts    []struct {
			Handle    string  `json:"handle"`
			CreatedAt string  `json:"createdAt"`
			LastSeen  *string `json:"lastSeen"`
			Devices   int     `json:"devices"`
			Verified  bool    `json:"verified"`
			Probe     bool    `json:"probe"`
		} `json:"accounts"`
	}
	remarshal(t, res.body, &body)

	want := adminFigures{
		// Hasyame, recent, gone, old, pending; the probe is not a person.
		Accounts:    5,
		Unconfirmed: 1,
		// One each for Hasyame, recent and old; gone has none, pending never signed in.
		Devices:     3,
		ActiveDay:   2,
		ActiveWeek:  2,
		ActiveMonth: 2,
		NewWeek:     4,
		NewMonth:    4,
	}
	if body.Figures != want {
		t.Fatalf("figures = %+v\nwant      %+v", body.Figures, want)
	}

	if len(body.Accounts) != 6 {
		t.Fatalf("listed %d accounts, want 6 (the probe included)", len(body.Accounts))
	}
	byHandle := map[string]int{}
	for i, a := range body.Accounts {
		byHandle[a.Handle] = i
	}
	if a := body.Accounts[byHandle["liveprobe-a"]]; !a.Probe {
		t.Errorf("the probe is not marked as one")
	}
	if a := body.Accounts[byHandle["gone"]]; a.LastSeen != nil || a.Devices != 0 {
		t.Errorf("gone: lastSeen %v devices %d, want null and 0", a.LastSeen, a.Devices)
	}
	if a := body.Accounts[byHandle["pending"]]; a.Verified {
		t.Errorf("pending is listed as confirmed")
	}
	// Most recent activity first; accounts with none last.
	if byHandle["old"] < byHandle["recent"] || byHandle["gone"] < byHandle["old"] || byHandle["pending"] < byHandle["old"] {
		t.Errorf("order: %v", byHandle)
	}
}

// The address identifies a person and the overview has no use for it.
func TestAdminOverviewNeverCarriesAnAddress(t *testing.T) {
	s := newTestServer(t)
	s.SetAdmins("Hasyame")
	owner := register(t, s, "Hasyame", adminPassword).str("token")
	register(t, s, "someone", adminPassword)

	rec := call(t, s, "GET", "/v1/admin/overview", owner, nil)
	encoded, err := json.Marshal(rec.body)
	if err != nil {
		t.Fatal(err)
	}
	for _, leak := range []string{"@example.test", "email", "token", "password", "recovery"} {
		if strings.Contains(strings.ToLower(string(encoded)), leak) {
			t.Errorf("overview mentions %q: %s", leak, encoded)
		}
	}
}

// --- helpers -------------------------------------------------------------------

func setAccountTimes(t *testing.T, s *Server, handle string, created, lastSeen time.Time) {
	t.Helper()
	ctx := context.Background()
	if _, err := s.store.db.ExecContext(ctx,
		`UPDATE account SET created_at = ? WHERE handle = ?`, created.UnixMilli(), handle); err != nil {
		t.Fatal(err)
	}
	if _, err := s.store.db.ExecContext(ctx,
		`UPDATE device SET last_seen = ? WHERE account_id = (SELECT id FROM account WHERE handle = ?)`,
		lastSeen.UnixMilli(), handle); err != nil {
		t.Fatal(err)
	}
}

func deviceIDOf(t *testing.T, s *Server, token string) string {
	t.Helper()
	res := call(t, s, "GET", "/v1/auth/devices", token, nil)
	devices, _ := res.body["devices"].([]any)
	if len(devices) != 1 {
		t.Fatalf("devices: %v", res.body)
	}
	id, _ := devices[0].(map[string]any)["id"].(string)
	return id
}

func remarshal(t *testing.T, from any, to any) {
	t.Helper()
	encoded, err := json.Marshal(from)
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(encoded, to); err != nil {
		t.Fatal(err)
	}
}
