// Package planning stores user-defined training goals and the training schedule: planned
// sessions on calendar dates, added by hand or by an AI report (see package report).
// It intentionally keeps a lightweight schema appropriate for a single-user,
// work-in-progress application.
package planning

import (
	"context"
	"database/sql"
	"fmt"
	"time"
)

// Goal is a measurable training objective, e.g. "40 km per week".
type Goal struct {
	ID           string  `json:"id"`
	Type         string  `json:"type"` // "weekly_distance" | "monthly_distance"
	TargetMeters float64 `json:"targetMeters"`
	Active       bool    `json:"active"`
	CreatedAt    string  `json:"createdAt"`
}

const (
	GoalTypeWeeklyDistance  = "weekly_distance"
	GoalTypeMonthlyDistance = "monthly_distance"
)

// PlannedSession is a planned training session on a specific calendar date. ReportID is
// set when an AI report scheduled the session; empty for sessions added by hand.
type PlannedSession struct {
	ID                   string  `json:"id"`
	Date                 string  `json:"date"` // YYYY-MM-DD
	TrainingType         string  `json:"trainingType,omitempty"`
	Title                string  `json:"title,omitempty"`
	Description          string  `json:"description,omitempty"`
	TargetDistanceMeters float64 `json:"targetDistanceMeters,omitempty"`
	TargetDurationSecs   float64 `json:"targetDurationSeconds,omitempty"`
	TargetPaceSecPerKm   float64 `json:"targetPaceSecondsPerKm,omitempty"`
	TargetHeartRateMin   float64 `json:"targetHeartRateMin,omitempty"`
	TargetHeartRateMax   float64 `json:"targetHeartRateMax,omitempty"`
	Intensity            string  `json:"intensity,omitempty"` // "easy" | "moderate" | "hard" | "recovery"
	Notes                string  `json:"notes,omitempty"`
	ReportID             string  `json:"reportId,omitempty"`
	CreatedAt            string  `json:"createdAt,omitempty"`
}

// Intensities lists the accepted PlannedSession.Intensity values ("" is also allowed).
var Intensities = []string{"easy", "moderate", "hard", "recovery"}

// dbExecer is satisfied by *sql.DB and *sql.Tx.
type dbExecer interface {
	ExecContext(ctx context.Context, query string, args ...any) (sql.Result, error)
}

const plannedSessionColumns = `id, date, COALESCE(training_type, ''), COALESCE(title, ''), COALESCE(description, ''), COALESCE(target_distance_meters, 0), COALESCE(target_duration_seconds, 0), COALESCE(target_pace_sec_per_km, 0), COALESCE(target_heart_rate_min, 0), COALESCE(target_heart_rate_max, 0), COALESCE(intensity, ''), COALESCE(notes, ''), COALESCE(report_id, ''), created_at`

type rowScanner interface {
	Scan(dest ...any) error
}

func scanPlannedSession(row rowScanner) (PlannedSession, error) {
	var s PlannedSession
	err := row.Scan(&s.ID, &s.Date, &s.TrainingType, &s.Title, &s.Description,
		&s.TargetDistanceMeters, &s.TargetDurationSecs, &s.TargetPaceSecPerKm,
		&s.TargetHeartRateMin, &s.TargetHeartRateMax, &s.Intensity, &s.Notes, &s.ReportID, &s.CreatedAt)
	return s, err
}

func EnsureTables(ctx context.Context, db *sql.DB) error {
	statements := []string{
		`CREATE TABLE IF NOT EXISTS goals (
			id TEXT PRIMARY KEY,
			type TEXT NOT NULL,
			target_meters REAL NOT NULL,
			active INTEGER NOT NULL DEFAULT 1,
			created_at TEXT NOT NULL
		);`,
		`CREATE TABLE IF NOT EXISTS planned_sessions (
			id TEXT PRIMARY KEY,
			date TEXT NOT NULL,
			training_type TEXT,
			title TEXT,
			target_distance_meters REAL,
			target_duration_seconds REAL,
			target_pace_sec_per_km REAL,
			notes TEXT,
			created_at TEXT NOT NULL
		);`,
		`CREATE INDEX IF NOT EXISTS idx_planned_sessions_date ON planned_sessions(date);`,
	}
	for _, stmt := range statements {
		if _, err := db.ExecContext(ctx, stmt); err != nil {
			return fmt.Errorf("ensure planning tables: %w", err)
		}
	}
	// Columns added after the first release of planned_sessions.
	for _, col := range []struct{ name, def string }{
		{"description", "TEXT"},
		{"target_heart_rate_min", "REAL"},
		{"target_heart_rate_max", "REAL"},
		{"intensity", "TEXT"},
		{"report_id", "TEXT"},
	} {
		if err := addColumnIfMissing(ctx, db, "planned_sessions", col.name, col.def); err != nil {
			return err
		}
	}
	if _, err := db.ExecContext(ctx, `CREATE INDEX IF NOT EXISTS idx_planned_sessions_report ON planned_sessions(report_id);`); err != nil {
		return fmt.Errorf("ensure planning tables: %w", err)
	}
	return nil
}

func addColumnIfMissing(ctx context.Context, db *sql.DB, table, column, definition string) error {
	rows, err := db.QueryContext(ctx, fmt.Sprintf("PRAGMA table_info(%s)", table))
	if err != nil {
		return fmt.Errorf("inspect %s: %w", table, err)
	}
	defer rows.Close()
	for rows.Next() {
		var (
			cid, notNull, pk int
			name, colType    string
			dflt             sql.NullString
		)
		if err := rows.Scan(&cid, &name, &colType, &notNull, &dflt, &pk); err != nil {
			return fmt.Errorf("inspect %s: %w", table, err)
		}
		if name == column {
			return nil
		}
	}
	if err := rows.Err(); err != nil {
		return fmt.Errorf("inspect %s: %w", table, err)
	}
	if _, err := db.ExecContext(ctx, fmt.Sprintf("ALTER TABLE %s ADD COLUMN %s %s", table, column, definition)); err != nil {
		return fmt.Errorf("add %s.%s: %w", table, column, err)
	}
	return nil
}

// --- Goals ---

func InsertGoal(ctx context.Context, db *sql.DB, g Goal) error {
	if g.CreatedAt == "" {
		g.CreatedAt = time.Now().UTC().Format(time.RFC3339)
	}
	_, err := db.ExecContext(ctx,
		`INSERT INTO goals (id, type, target_meters, active, created_at) VALUES (?, ?, ?, ?, ?)`,
		g.ID, g.Type, g.TargetMeters, boolToInt(g.Active), g.CreatedAt,
	)
	if err != nil {
		return fmt.Errorf("insert goal: %w", err)
	}
	return nil
}

func ListGoals(ctx context.Context, db *sql.DB) ([]Goal, error) {
	if db == nil {
		return []Goal{}, nil
	}
	rows, err := db.QueryContext(ctx, `SELECT id, type, target_meters, active, created_at FROM goals ORDER BY created_at DESC`)
	if err != nil {
		return nil, fmt.Errorf("list goals: %w", err)
	}
	defer rows.Close()

	goals := make([]Goal, 0)
	for rows.Next() {
		var g Goal
		var active int
		if err := rows.Scan(&g.ID, &g.Type, &g.TargetMeters, &active, &g.CreatedAt); err != nil {
			return nil, fmt.Errorf("scan goal: %w", err)
		}
		g.Active = active != 0
		goals = append(goals, g)
	}
	return goals, rows.Err()
}

func UpdateGoal(ctx context.Context, db *sql.DB, id string, targetMeters float64, active bool) error {
	res, err := db.ExecContext(ctx,
		`UPDATE goals SET target_meters = ?, active = ? WHERE id = ?`,
		targetMeters, boolToInt(active), id,
	)
	if err != nil {
		return fmt.Errorf("update goal: %w", err)
	}
	rows, _ := res.RowsAffected()
	if rows == 0 {
		return fmt.Errorf("goal not found: %s", id)
	}
	return nil
}

func DeleteGoal(ctx context.Context, db *sql.DB, id string) error {
	res, err := db.ExecContext(ctx, `DELETE FROM goals WHERE id = ?`, id)
	if err != nil {
		return fmt.Errorf("delete goal: %w", err)
	}
	rows, _ := res.RowsAffected()
	if rows == 0 {
		return fmt.Errorf("goal not found: %s", id)
	}
	return nil
}

// --- Planned sessions ---

func InsertPlannedSession(ctx context.Context, db *sql.DB, s PlannedSession) error {
	return insertPlannedSession(ctx, db, s)
}

func insertPlannedSession(ctx context.Context, db dbExecer, s PlannedSession) error {
	if s.CreatedAt == "" {
		s.CreatedAt = time.Now().UTC().Format(time.RFC3339)
	}
	_, err := db.ExecContext(ctx,
		`INSERT INTO planned_sessions (id, date, training_type, title, description, target_distance_meters, target_duration_seconds, target_pace_sec_per_km, target_heart_rate_min, target_heart_rate_max, intensity, notes, report_id, created_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, NULLIF(?, ''), ?)`,
		s.ID, s.Date, s.TrainingType, s.Title, s.Description, s.TargetDistanceMeters, s.TargetDurationSecs, s.TargetPaceSecPerKm,
		s.TargetHeartRateMin, s.TargetHeartRateMax, s.Intensity, s.Notes, s.ReportID, s.CreatedAt,
	)
	if err != nil {
		return fmt.Errorf("insert planned session: %w", err)
	}
	return nil
}

// UpdatePlannedSession edits a session's content. The report that scheduled it, if any,
// is kept.
func UpdatePlannedSession(ctx context.Context, db *sql.DB, s PlannedSession) error {
	res, err := db.ExecContext(ctx,
		`UPDATE planned_sessions SET date = ?, training_type = ?, title = ?, description = ?, target_distance_meters = ?, target_duration_seconds = ?, target_pace_sec_per_km = ?, target_heart_rate_min = ?, target_heart_rate_max = ?, intensity = ?, notes = ?
		WHERE id = ?`,
		s.Date, s.TrainingType, s.Title, s.Description, s.TargetDistanceMeters, s.TargetDurationSecs, s.TargetPaceSecPerKm,
		s.TargetHeartRateMin, s.TargetHeartRateMax, s.Intensity, s.Notes, s.ID,
	)
	if err != nil {
		return fmt.Errorf("update planned session: %w", err)
	}
	rows, _ := res.RowsAffected()
	if rows == 0 {
		return fmt.Errorf("planned session not found: %s", s.ID)
	}
	return nil
}

func DeletePlannedSession(ctx context.Context, db *sql.DB, id string) error {
	res, err := db.ExecContext(ctx, `DELETE FROM planned_sessions WHERE id = ?`, id)
	if err != nil {
		return fmt.Errorf("delete planned session: %w", err)
	}
	rows, _ := res.RowsAffected()
	if rows == 0 {
		return fmt.Errorf("planned session not found: %s", id)
	}
	return nil
}

// ReplaceRange deletes every planned session dated from..to (inclusive, YYYY-MM-DD; an
// empty to means no upper bound) and inserts sessions in their place. It returns the
// number of sessions removed. Callers validate that sessions fall inside the range.
func ReplaceRange(ctx context.Context, tx *sql.Tx, from, to string, sessions []PlannedSession) (int, error) {
	var (
		res sql.Result
		err error
	)
	if to == "" {
		res, err = tx.ExecContext(ctx, `DELETE FROM planned_sessions WHERE date >= ?`, from)
	} else {
		res, err = tx.ExecContext(ctx, `DELETE FROM planned_sessions WHERE date >= ? AND date <= ?`, from, to)
	}
	if err != nil {
		return 0, fmt.Errorf("clear planned sessions: %w", err)
	}
	removed, _ := res.RowsAffected()
	for _, s := range sessions {
		if err := insertPlannedSession(ctx, tx, s); err != nil {
			return 0, err
		}
	}
	return int(removed), nil
}

// UnlinkReport detaches the sessions a report scheduled from it; they stay on the calendar.
func UnlinkReport(ctx context.Context, tx *sql.Tx, reportID string) error {
	if _, err := tx.ExecContext(ctx, `UPDATE planned_sessions SET report_id = NULL WHERE report_id = ?`, reportID); err != nil {
		return fmt.Errorf("unlink report sessions: %w", err)
	}
	return nil
}

func ListPlannedSessionsInRange(ctx context.Context, db *sql.DB, start, end string) ([]PlannedSession, error) {
	if db == nil {
		return []PlannedSession{}, nil
	}
	return queryPlannedSessions(ctx, db,
		`SELECT `+plannedSessionColumns+` FROM planned_sessions WHERE date >= ? AND date <= ? ORDER BY date ASC, created_at ASC`,
		start, end)
}

// ListPlannedSessionsByReport returns the sessions a report scheduled that are still on
// the calendar.
func ListPlannedSessionsByReport(ctx context.Context, db *sql.DB, reportID string) ([]PlannedSession, error) {
	if db == nil {
		return []PlannedSession{}, nil
	}
	return queryPlannedSessions(ctx, db,
		`SELECT `+plannedSessionColumns+` FROM planned_sessions WHERE report_id = ? ORDER BY date ASC, created_at ASC`,
		reportID)
}

func queryPlannedSessions(ctx context.Context, db *sql.DB, query string, args ...any) ([]PlannedSession, error) {
	rows, err := db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("list planned sessions: %w", err)
	}
	defer rows.Close()

	sessions := make([]PlannedSession, 0)
	for rows.Next() {
		s, err := scanPlannedSession(rows)
		if err != nil {
			return nil, fmt.Errorf("scan planned session: %w", err)
		}
		sessions = append(sessions, s)
	}
	return sessions, rows.Err()
}

func GetPlannedSession(ctx context.Context, db *sql.DB, id string) (PlannedSession, error) {
	s, err := scanPlannedSession(db.QueryRowContext(ctx,
		`SELECT `+plannedSessionColumns+` FROM planned_sessions WHERE id = ?`, id))
	if err != nil {
		return PlannedSession{}, fmt.Errorf("get planned session %s: %w", id, err)
	}
	return s, nil
}

func boolToInt(v bool) int {
	if v {
		return 1
	}
	return 0
}
