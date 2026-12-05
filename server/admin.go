package main

import (
	"context"
	"database/sql"
	"net/http"
	"strings"
	"time"
)

/*
The administrator's overview: how many accounts this instance holds, how many
were used lately, and the list of them. Read-only by design.

**What it shows, and what it does not.** Counts, and per account the pseudonym,
when it was made, whether its address is confirmed, how many devices are signed
in and when one was last seen. All of that is already in the database for the
account to work; nothing new is collected to feed this page. The address is
deliberately absent: it identifies a person, and nothing here needs it. There
are no actions either. Deleting an account stays something only its owner can
do, with their password (handleDeleteAccount).

**Who is an administrator.** Whoever the -admin flag names, by handle. A flag
rather than a column, so that no request can make anybody an administrator, the
schema is untouched, and removing the role is a restart without it. The handle
alone is not the credential: the request must carry a live device token for
that account, with its address confirmed, like every other authenticated route.

**What a refusal looks like.** `not_found`, the same envelope as an unknown
route. A non-administrator has no use for knowing the endpoint exists, and the
web client treats any failure as "not an administrator" and offers nothing.
Refusals are not logged: the account page asks on every visit, to know whether
to offer the entry, so a refusal is the ordinary answer and logging it would
bury the log. Each administrator read is logged instead.

**What it does not count.** The live probe's accounts (deploy/live-probe.py)
sign in from the server itself every few minutes. They are listed, marked as
probes, and left out of every figure, which would otherwise never fall below
two active accounts.
*/

const probeHandlePrefix = "liveprobe-"

// isProbeHandle reports whether an account belongs to the deployment's own
// live probe rather than to a person.
func isProbeHandle(handle string) bool {
	return strings.HasPrefix(strings.ToLower(handle), probeHandlePrefix)
}

/*
SetAdmins names the administrators, from a comma-separated list of handles.

Handles are compared case-insensitively, as everywhere else on this server.
Blank entries are ignored, so a trailing comma or an empty flag names nobody.
*/
func (s *Server) SetAdmins(list string) []string {
	s.admins = map[string]struct{}{}
	var named []string
	for _, entry := range strings.Split(list, ",") {
		handle := strings.TrimSpace(entry)
		if handle == "" {
			continue
		}
		s.admins[strings.ToLower(handle)] = struct{}{}
		named = append(named, handle)
	}
	return named
}

func (s *Server) isAdmin(account Account) bool {
	_, ok := s.admins[strings.ToLower(account.Handle)]
	return ok
}

// adminOnly wraps an authenticated handler so that only a named administrator
// reaches it. Everything else the authenticated middleware checks still holds.
func (s *Server) adminOnly(next authedHandler) http.HandlerFunc {
	return s.authenticated(func(w http.ResponseWriter, r *http.Request, sess session) {
		if !s.isAdmin(sess.account) {
			writeError(w, r, apiError{status: http.StatusNotFound, code: "not_found"})
			return
		}
		next(w, r, sess)
	})
}

// AdminAccount is one line of the overview's list.
type AdminAccount struct {
	Handle    string
	CreatedAt time.Time
	// Zero when no device is signed in, which happens after signing out
	// everywhere.
	LastSeen time.Time
	Devices  int
	Verified bool
	Probe    bool
}

// AdminOverview is everything the overview page shows, as of Now.
type AdminOverview struct {
	Now      time.Time
	Accounts []AdminAccount
}

// AdminOverview reads every account with its device count and latest activity.
// Ordered by most recent activity, then newest first for accounts with none.
func (s *Store) AdminOverview(ctx context.Context, now time.Time) (AdminOverview, error) {
	rows, err := s.db.QueryContext(ctx, `
		SELECT a.handle, a.created_at, a.email, a.email_verified_at,
		       COUNT(d.id), MAX(d.last_seen)
		  FROM account a
		  LEFT JOIN device d ON d.account_id = a.id
		 GROUP BY a.id
		 ORDER BY MAX(d.last_seen) IS NULL, MAX(d.last_seen) DESC, a.created_at DESC`)
	if err != nil {
		return AdminOverview{}, err
	}
	defer func() { _ = rows.Close() }()

	out := AdminOverview{Now: now.UTC(), Accounts: []AdminAccount{}}
	for rows.Next() {
		var a AdminAccount
		var created int64
		var email sql.NullString
		var verifiedAt, lastSeen sql.NullInt64
		if err := rows.Scan(&a.Handle, &created, &email, &verifiedAt, &a.Devices, &lastSeen); err != nil {
			return AdminOverview{}, err
		}
		a.CreatedAt = time.UnixMilli(created).UTC()
		if lastSeen.Valid {
			a.LastSeen = time.UnixMilli(lastSeen.Int64).UTC()
		}
		// The same rule as Account.EmailVerified: no address means nothing to
		// confirm.
		a.Verified = !email.Valid || email.String == "" || verifiedAt.Valid
		a.Probe = isProbeHandle(a.Handle)
		out.Accounts = append(out.Accounts, a)
	}
	return out, rows.Err()
}

// adminFigures are the counts at the top of the page, over people only.
type adminFigures struct {
	Accounts    int `json:"accounts"`
	Unconfirmed int `json:"unconfirmed"`
	Devices     int `json:"devices"`
	ActiveDay   int `json:"activeDay"`
	ActiveWeek  int `json:"activeWeek"`
	ActiveMonth int `json:"activeMonth"`
	NewWeek     int `json:"newWeek"`
	NewMonth    int `json:"newMonth"`
}

func (o AdminOverview) figures() adminFigures {
	day := o.Now.Add(-24 * time.Hour)
	week := o.Now.Add(-7 * 24 * time.Hour)
	month := o.Now.Add(-30 * 24 * time.Hour)

	var f adminFigures
	for _, a := range o.Accounts {
		if a.Probe {
			continue
		}
		f.Accounts++
		f.Devices += a.Devices
		if !a.Verified {
			f.Unconfirmed++
		}
		if a.LastSeen.After(day) {
			f.ActiveDay++
		}
		if a.LastSeen.After(week) {
			f.ActiveWeek++
		}
		if a.LastSeen.After(month) {
			f.ActiveMonth++
		}
		if a.CreatedAt.After(week) {
			f.NewWeek++
		}
		if a.CreatedAt.After(month) {
			f.NewMonth++
		}
	}
	return f
}

func (s *Server) handleAdminOverview(w http.ResponseWriter, r *http.Request, sess session) {
	overview, err := s.store.AdminOverview(r.Context(), time.Now())
	if err != nil {
		s.fail(w, r, "admin overview", err)
		return
	}

	list := make([]map[string]any, 0, len(overview.Accounts))
	for _, a := range overview.Accounts {
		var lastSeen any
		if !a.LastSeen.IsZero() {
			lastSeen = a.LastSeen.Format(time.RFC3339)
		}
		list = append(list, map[string]any{
			"handle":    a.Handle,
			"createdAt": a.CreatedAt.Format(time.RFC3339),
			"lastSeen":  lastSeen,
			"devices":   a.Devices,
			"verified":  a.Verified,
			"probe":     a.Probe,
		})
	}

	s.log.Info("admin overview", "account", sess.account.ID)
	writeJSON(w, http.StatusOK, map[string]any{
		"generatedAt": overview.Now.Format(time.RFC3339),
		"figures":     overview.figures(),
		"accounts":    list,
	})
}
