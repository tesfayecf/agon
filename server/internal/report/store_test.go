package report

import (
	"context"
	"database/sql"
	"errors"
	"path/filepath"
	"strings"
	"testing"

	"github.com/tesfayecf/agon/server/internal/planning"
	"github.com/tesfayecf/agon/server/internal/sqlite"
)

func openDB(t *testing.T) *sql.DB {
	t.Helper()
	ctx := context.Background()
	db, err := sqlite.Open(ctx, sqlite.Config{Path: filepath.Join(t.TempDir(), "report.db")})
	if err != nil {
		t.Fatalf("open sqlite: %v", err)
	}
	t.Cleanup(func() { _ = db.Close() })
	if err := planning.EnsureTables(ctx, db); err != nil {
		t.Fatalf("ensure planning tables: %v", err)
	}
	if err := EnsureTables(ctx, db); err != nil {
		t.Fatalf("ensure report tables: %v", err)
	}
	return db
}

func TestValidate(t *testing.T) {
	t.Parallel()
	const today = "2026-10-17"
	cases := []struct {
		name string
		in   Input
		want string // substring of the error; "" means valid
	}{
		{"valid without schedule", Input{Title: "T", Body: "B"}, ""},
		{"title required", Input{Title: "  ", Body: "B"}, "title is required"},
		{"body required", Input{Title: "T"}, "body is required"},
		{"open-ended window far ahead", Input{Title: "T", Body: "B", Schedule: &ScheduleChange{From: today, Sessions: []planning.PlannedSession{{Date: "2028-01-01"}}}}, ""},
		{"from in the past", Input{Title: "T", Body: "B", Schedule: &ScheduleChange{From: "2026-10-16"}}, "in the past"},
		{"from missing", Input{Title: "T", Body: "B", Schedule: &ScheduleChange{}}, "schedule.from is required"},
		{"to before from", Input{Title: "T", Body: "B", Schedule: &ScheduleChange{From: "2026-10-20", To: "2026-10-19"}}, "must not be before"},
		{"session outside window", Input{Title: "T", Body: "B", Schedule: &ScheduleChange{From: "2026-10-20", To: "2026-10-25", Sessions: []planning.PlannedSession{{Date: "2026-10-26"}}}}, "outside the schedule window"},
		{"session before from", Input{Title: "T", Body: "B", Schedule: &ScheduleChange{From: "2026-10-20", Sessions: []planning.PlannedSession{{Date: "2026-10-19"}}}}, "outside the schedule window"},
		{"bad session date", Input{Title: "T", Body: "B", Schedule: &ScheduleChange{From: today, Sessions: []planning.PlannedSession{{Date: "soon"}}}}, "date must be YYYY-MM-DD"},
		{"bad intensity", Input{Title: "T", Body: "B", Schedule: &ScheduleChange{From: today, Sessions: []planning.PlannedSession{{Date: today, Intensity: "max"}}}}, "intensity"},
	}
	for _, tc := range cases {
		err := tc.in.Validate(today)
		if tc.want == "" && err != nil {
			t.Errorf("%s: unexpected error %v", tc.name, err)
		}
		if tc.want != "" && (err == nil || !strings.Contains(err.Error(), tc.want)) {
			t.Errorf("%s: expected error containing %q, got %v", tc.name, tc.want, err)
		}
	}
}

func TestCreateReplacesScheduleWindowAndDeleteUnlinks(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	db := openDB(t)
	const today = "2026-10-17"

	for _, s := range []planning.PlannedSession{
		{ID: "past", Date: "2026-10-10", Title: "Past"},
		{ID: "before", Date: "2026-10-18", Title: "Before window"},
		{ID: "inside", Date: "2026-10-21", Title: "Inside window"},
		{ID: "after", Date: "2026-11-30", Title: "After window"},
	} {
		if err := planning.InsertPlannedSession(ctx, db, s); err != nil {
			t.Fatalf("insert: %v", err)
		}
	}

	first, sessions, err := Create(ctx, db, Input{
		Title: "Block review",
		Body:  "## Analysis\nGood.",
		Schedule: &ScheduleChange{From: "2026-10-20", To: "2026-10-26", Sessions: []planning.PlannedSession{
			{Date: "2026-10-24", Title: "Long run", Intensity: "easy"},
			{Date: "2026-10-22", Title: "Tempo", Intensity: "hard"},
		}},
	}, today)
	if err != nil {
		t.Fatalf("create: %v", err)
	}
	if first.SessionsAdded != 2 || first.SessionsRemoved != 1 || first.ScheduleFrom != "2026-10-20" || first.ScheduleTo != "2026-10-26" {
		t.Fatalf("unexpected report schedule summary: %+v", first)
	}
	if len(sessions) != 2 || sessions[0].Title != "Tempo" || sessions[0].ReportID != first.ID {
		t.Fatalf("expected sorted sessions linked to the report, got %+v", sessions)
	}

	titles := func() string {
		all, err := planning.ListPlannedSessionsInRange(ctx, db, "2000-01-01", "2099-12-31")
		if err != nil {
			t.Fatalf("list: %v", err)
		}
		var out []string
		for _, s := range all {
			out = append(out, s.Title)
		}
		return strings.Join(out, ",")
	}
	if got := titles(); got != "Past,Before window,Tempo,Long run,After window" {
		t.Fatalf("unexpected schedule after windowed change: %s", got)
	}

	// An open-ended change replaces everything from its start, however far ahead.
	second, _, err := Create(ctx, db, Input{
		Title:    "Re-plan",
		Body:     "Injury.",
		Schedule: &ScheduleChange{From: "2026-10-22", Sessions: []planning.PlannedSession{{Date: "2027-09-01", Title: "Race"}}},
	}, today)
	if err != nil {
		t.Fatalf("create open-ended: %v", err)
	}
	if second.SessionsRemoved != 3 || second.ScheduleTo != "" {
		t.Fatalf("expected 3 removed with open-ended window, got %+v", second)
	}
	if got := titles(); got != "Past,Before window,Race" {
		t.Fatalf("unexpected schedule after open-ended change: %s", got)
	}

	if _, linked, err := Get(ctx, db, first.ID); err != nil || len(linked) != 0 {
		t.Fatalf("expected first report to have no remaining sessions, got %v %v", linked, err)
	}
	list, err := List(ctx, db)
	if err != nil || len(list) != 2 || list[0].ID != second.ID {
		t.Fatalf("expected newest report first, got %+v %v", list, err)
	}

	if err := Delete(ctx, db, second.ID); err != nil {
		t.Fatalf("delete: %v", err)
	}
	if _, _, err := Get(ctx, db, second.ID); !errors.Is(err, ErrNotFound) {
		t.Fatalf("expected ErrNotFound after delete, got %v", err)
	}
	race, err := planning.ListPlannedSessionsInRange(ctx, db, "2027-09-01", "2027-09-01")
	if err != nil || len(race) != 1 || race[0].ReportID != "" {
		t.Fatalf("expected the race to stay on the calendar, unlinked: %+v %v", race, err)
	}
	if err := Delete(ctx, db, second.ID); !errors.Is(err, ErrNotFound) {
		t.Fatalf("expected ErrNotFound deleting twice, got %v", err)
	}
}

func TestCreateRejectsPastScheduleWithoutWriting(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	db := openDB(t)
	_, _, err := Create(ctx, db, Input{Title: "T", Body: "B", Schedule: &ScheduleChange{From: "2026-01-01"}}, "2026-10-17")
	if err == nil {
		t.Fatalf("expected error for a past schedule window")
	}
	if list, _ := List(ctx, db); len(list) != 0 {
		t.Fatalf("expected no report stored, got %+v", list)
	}
}
