// Package report stores AI reports: an AI agent's analysis of the athlete's progress and
// current state. A report stands on its own — it is not tied to a race, a period or a
// plan. When an agent files a report it may also rewrite the training schedule from
// today onwards (see ScheduleChange); the sessions it schedules keep a link to the report.
package report

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"slices"
	"sort"
	"strings"
	"time"

	"github.com/tesfayecf/agon/server/internal/planning"
)

const dateLayout = "2006-01-02"

// ErrNotFound is returned when a report does not exist.
var ErrNotFound = errors.New("report not found")

// Report is an AI agent's analysis. ScheduleFrom/ScheduleTo describe the window of the
// training schedule the report rewrote (both empty when it did not touch the schedule;
// an empty ScheduleTo with a ScheduleFrom means "from then on").
type Report struct {
	ID              string `json:"id"`
	Title           string `json:"title"`
	Summary         string `json:"summary,omitempty"`
	Body            string `json:"body"`             // Markdown
	Author          string `json:"author,omitempty"` // e.g. the agent or model name
	ScheduleFrom    string `json:"scheduleFrom,omitempty"`
	ScheduleTo      string `json:"scheduleTo,omitempty"`
	SessionsAdded   int    `json:"sessionsAdded"`
	SessionsRemoved int    `json:"sessionsRemoved"`
	CreatedAt       string `json:"createdAt"`
}

// ScheduleChange replaces every planned session dated From..To (inclusive) with
// Sessions. From must not be in the past; an empty To leaves the window open-ended, so
// the whole future schedule from From onwards is replaced.
type ScheduleChange struct {
	From     string                    `json:"from"`
	To       string                    `json:"to,omitempty"`
	Sessions []planning.PlannedSession `json:"sessions"`
}

// Input is what an agent submits to file a report.
type Input struct {
	Title    string          `json:"title"`
	Summary  string          `json:"summary,omitempty"`
	Body     string          `json:"body"`
	Author   string          `json:"author,omitempty"`
	Schedule *ScheduleChange `json:"schedule,omitempty"`
}

func EnsureTables(ctx context.Context, db *sql.DB) error {
	statements := []string{
		`CREATE TABLE IF NOT EXISTS reports (
			id TEXT PRIMARY KEY,
			title TEXT NOT NULL,
			summary TEXT,
			body TEXT NOT NULL,
			author TEXT,
			schedule_from TEXT,
			schedule_to TEXT,
			sessions_added INTEGER NOT NULL DEFAULT 0,
			sessions_removed INTEGER NOT NULL DEFAULT 0,
			created_at TEXT NOT NULL
		);`,
		`CREATE INDEX IF NOT EXISTS idx_reports_created_at ON reports(created_at);`,
	}
	for _, stmt := range statements {
		if _, err := db.ExecContext(ctx, stmt); err != nil {
			return fmt.Errorf("ensure report tables: %w", err)
		}
	}
	return nil
}

// Validate checks a report and its schedule change against today (YYYY-MM-DD), trims
// text fields and sorts the scheduled sessions by date.
func (in *Input) Validate(today string) error {
	in.Title = strings.TrimSpace(in.Title)
	in.Summary = strings.TrimSpace(in.Summary)
	in.Body = strings.TrimSpace(in.Body)
	in.Author = strings.TrimSpace(in.Author)
	if in.Title == "" {
		return fmt.Errorf("title is required")
	}
	if in.Body == "" {
		return fmt.Errorf("body is required")
	}
	if in.Schedule == nil {
		return nil
	}

	sc := in.Schedule
	from, err := time.Parse(dateLayout, sc.From)
	if err != nil {
		return fmt.Errorf("schedule.from is required (YYYY-MM-DD)")
	}
	if sc.From < today {
		return fmt.Errorf("schedule.from %s is in the past; the schedule can only be changed from today (%s) onwards", sc.From, today)
	}
	if sc.To != "" {
		to, err := time.Parse(dateLayout, sc.To)
		if err != nil {
			return fmt.Errorf("schedule.to must be YYYY-MM-DD")
		}
		if to.Before(from) {
			return fmt.Errorf("schedule.to must not be before schedule.from")
		}
	}
	for i, s := range sc.Sessions {
		if _, err := time.Parse(dateLayout, s.Date); err != nil {
			return fmt.Errorf("session %d: date must be YYYY-MM-DD", i+1)
		}
		if s.Date < sc.From || (sc.To != "" && s.Date > sc.To) {
			return fmt.Errorf("session %d: date %s is outside the schedule window %s", i+1, s.Date, window(sc.From, sc.To))
		}
		if s.Intensity != "" && !slices.Contains(planning.Intensities, s.Intensity) {
			return fmt.Errorf("session %d: intensity must be one of %s", i+1, strings.Join(planning.Intensities, ", "))
		}
	}
	sort.SliceStable(sc.Sessions, func(a, b int) bool { return sc.Sessions[a].Date < sc.Sessions[b].Date })
	return nil
}

func window(from, to string) string {
	if to == "" {
		return from + " onwards"
	}
	return from + ".." + to
}

// Create validates and stores a report and applies its schedule change in one
// transaction. today (YYYY-MM-DD) bounds how far back the schedule may be changed.
func Create(ctx context.Context, db *sql.DB, in Input, today string) (Report, []planning.PlannedSession, error) {
	if db == nil {
		return Report{}, nil, fmt.Errorf("database not available")
	}
	if err := in.Validate(today); err != nil {
		return Report{}, nil, err
	}

	now := time.Now().UTC()
	r := Report{
		ID:        fmt.Sprintf("report-%d", now.UnixNano()),
		Title:     in.Title,
		Summary:   in.Summary,
		Body:      in.Body,
		Author:    in.Author,
		CreatedAt: now.Format(time.RFC3339),
	}

	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return Report{}, nil, fmt.Errorf("begin report tx: %w", err)
	}
	defer func() { _ = tx.Rollback() }()

	sessions := []planning.PlannedSession{}
	if sc := in.Schedule; sc != nil {
		sessions = make([]planning.PlannedSession, len(sc.Sessions))
		for i, s := range sc.Sessions {
			s.ID = fmt.Sprintf("planned-%d-%d", now.UnixNano(), i)
			s.ReportID = r.ID
			s.CreatedAt = r.CreatedAt
			sessions[i] = s
		}
		removed, err := planning.ReplaceRange(ctx, tx, sc.From, sc.To, sessions)
		if err != nil {
			return Report{}, nil, err
		}
		r.ScheduleFrom, r.ScheduleTo = sc.From, sc.To
		r.SessionsAdded, r.SessionsRemoved = len(sessions), removed
	}

	if _, err := tx.ExecContext(ctx,
		`INSERT INTO reports (id, title, summary, body, author, schedule_from, schedule_to, sessions_added, sessions_removed, created_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		r.ID, r.Title, r.Summary, r.Body, r.Author, r.ScheduleFrom, r.ScheduleTo, r.SessionsAdded, r.SessionsRemoved, r.CreatedAt,
	); err != nil {
		return Report{}, nil, fmt.Errorf("insert report: %w", err)
	}
	if err := tx.Commit(); err != nil {
		return Report{}, nil, fmt.Errorf("commit report: %w", err)
	}
	return r, sessions, nil
}

const reportColumns = `id, title, COALESCE(summary, ''), body, COALESCE(author, ''), COALESCE(schedule_from, ''), COALESCE(schedule_to, ''), sessions_added, sessions_removed, created_at`

func scanReport(row interface{ Scan(...any) error }) (Report, error) {
	var r Report
	err := row.Scan(&r.ID, &r.Title, &r.Summary, &r.Body, &r.Author, &r.ScheduleFrom, &r.ScheduleTo, &r.SessionsAdded, &r.SessionsRemoved, &r.CreatedAt)
	return r, err
}

// List returns all reports, newest first.
func List(ctx context.Context, db *sql.DB) ([]Report, error) {
	if db == nil {
		return []Report{}, nil
	}
	rows, err := db.QueryContext(ctx, `SELECT `+reportColumns+` FROM reports ORDER BY created_at DESC, id DESC`)
	if err != nil {
		return nil, fmt.Errorf("list reports: %w", err)
	}
	defer rows.Close()
	reports := make([]Report, 0)
	for rows.Next() {
		r, err := scanReport(rows)
		if err != nil {
			return nil, fmt.Errorf("scan report: %w", err)
		}
		reports = append(reports, r)
	}
	return reports, rows.Err()
}

// Get returns a report and the sessions it scheduled that are still on the calendar.
func Get(ctx context.Context, db *sql.DB, id string) (Report, []planning.PlannedSession, error) {
	if db == nil {
		return Report{}, nil, fmt.Errorf("database not available")
	}
	r, err := scanReport(db.QueryRowContext(ctx, `SELECT `+reportColumns+` FROM reports WHERE id = ?`, id))
	if errors.Is(err, sql.ErrNoRows) {
		return Report{}, nil, fmt.Errorf("%w: %s", ErrNotFound, id)
	}
	if err != nil {
		return Report{}, nil, fmt.Errorf("get report %s: %w", id, err)
	}
	sessions, err := planning.ListPlannedSessionsByReport(ctx, db, id)
	if err != nil {
		return Report{}, nil, err
	}
	return r, sessions, nil
}

// Delete removes a report. The sessions it scheduled stay on the calendar, unlinked.
func Delete(ctx context.Context, db *sql.DB, id string) error {
	if db == nil {
		return fmt.Errorf("database not available")
	}
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("begin delete report tx: %w", err)
	}
	defer func() { _ = tx.Rollback() }()
	res, err := tx.ExecContext(ctx, `DELETE FROM reports WHERE id = ?`, id)
	if err != nil {
		return fmt.Errorf("delete report: %w", err)
	}
	if rows, _ := res.RowsAffected(); rows == 0 {
		return fmt.Errorf("%w: %s", ErrNotFound, id)
	}
	if err := planning.UnlinkReport(ctx, tx, id); err != nil {
		return err
	}
	return tx.Commit()
}

// Today is the date the schedule may be changed from (UTC, matching the calendar).
func Today() string {
	return time.Now().UTC().Format(dateLayout)
}
