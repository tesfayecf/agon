package mcp

import (
	"context"
	"path/filepath"
	"strings"
	"testing"

	"github.com/tesfayecf/agon/server/internal/activities"
	"github.com/tesfayecf/agon/server/internal/planning"
	"github.com/tesfayecf/agon/server/internal/report"
	"github.com/tesfayecf/agon/server/internal/sqlite"
)

func TestSetActivityWorkoutTool(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	db, err := sqlite.Open(ctx, sqlite.Config{Path: filepath.Join(t.TempDir(), "mcp.db")})
	if err != nil {
		t.Fatalf("open sqlite: %v", err)
	}
	defer db.Close()
	if err := activities.EnsureTable(ctx, db); err != nil {
		t.Fatalf("ensure table: %v", err)
	}
	if err := activities.InsertFileRecord(ctx, db, activities.FileRecord{ID: "fit-a", Filename: "a.fit", FileType: "FIT", S3Key: "k", Status: "success"}); err != nil {
		t.Fatalf("insert: %v", err)
	}
	tools := NewAgonToolProvider(db, nil)

	names := map[string]bool{}
	for _, tool := range tools.List(ctx) {
		names[tool.Name] = true
	}
	if !names["set_activity_workout"] || names["detect_intervals"] {
		t.Fatalf("expected only the manual workout tool, got %v", names)
	}

	call := func(args string) string {
		t.Helper()
		parts, err := tools.Call(ctx, "set_activity_workout", args)
		if err != nil || len(parts) == 0 {
			t.Fatalf("call: %v", err)
		}
		return parts[0].Text
	}

	out := call(`{"activityId":"fit-a","workoutType":"intervals","intervals":[{"kind":"work","start":60,"length":120,"label":"Rep 1"}]}`)
	if !strings.Contains(out, "Workout updated") {
		t.Fatalf("expected success, got %q", out)
	}
	rec, _ := activities.GetFileRecord(ctx, db, "fit-a")
	if rec.WorkoutType != "intervals" || len(rec.Intervals) != 1 || rec.Intervals[0].DurationSeconds != 120 {
		t.Fatalf("expected stored interval, got %+v", rec)
	}

	res := NewAgonResourceProvider(db, nil)
	if out, err := res.Read(ctx, "agon://activities/fit-a/workout"); err != nil || !strings.Contains(out, `"workoutType":"intervals"`) || !strings.Contains(out, `"label":"Rep 1"`) {
		t.Fatalf("expected workout resource, got %q %v", out, err)
	}

	if out := call(`{"activityId":"fit-a","workoutType":"easy","intervals":[{"kind":"work","start":0,"length":10}]}`); !strings.Contains(out, "Failed") {
		t.Fatalf("expected validation failure, got %q", out)
	}
	if out := call(`{"activityId":"missing","workoutType":"easy"}`); !strings.Contains(out, "Failed") {
		t.Fatalf("expected not-found failure, got %q", out)
	}
}

func TestCreateReportTool(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	db, err := sqlite.Open(ctx, sqlite.Config{Path: filepath.Join(t.TempDir(), "mcp.db")})
	if err != nil {
		t.Fatalf("open sqlite: %v", err)
	}
	defer db.Close()
	if err := planning.EnsureTables(ctx, db); err != nil {
		t.Fatalf("ensure planning tables: %v", err)
	}
	if err := report.EnsureTables(ctx, db); err != nil {
		t.Fatalf("ensure report tables: %v", err)
	}
	tools := NewAgonToolProvider(db, nil)

	names := map[string]bool{}
	for _, tool := range tools.List(ctx) {
		names[tool.Name] = true
	}
	for _, removed := range []string{"generate_training_plan", "set_plan_schedule", "update_plan_status", "create_planned_session"} {
		if names[removed] {
			t.Fatalf("expected %s to be gone, got %v", removed, names)
		}
	}
	if !names["create_report"] {
		t.Fatalf("expected create_report tool, got %v", names)
	}

	call := func(args string) string {
		t.Helper()
		parts, err := tools.Call(ctx, "create_report", args)
		if err != nil || len(parts) == 0 {
			t.Fatalf("call: %v", err)
		}
		return parts[0].Text
	}

	if out := call(`{"title":"State of play","body":"No changes needed."}`); !strings.Contains(out, "Report filed.") {
		t.Fatalf("expected report without schedule change, got %q", out)
	}
	today := report.Today()
	out := call(`{"title":"Re-plan","body":"Long horizon.","schedule":{"from":"` + today + `","sessions":[{"date":"2099-06-01","title":"Far race","intensity":"hard"}]}}`)
	if !strings.Contains(out, "Schedule "+today+" onwards: 0 sessions removed, 1 added.") {
		t.Fatalf("expected open-ended schedule change, got %q", out)
	}
	if out := call(`{"title":"Late","body":"x","schedule":{"from":"2000-01-01","sessions":[]}}`); !strings.Contains(out, "Failed") || !strings.Contains(out, "in the past") {
		t.Fatalf("expected past-window failure, got %q", out)
	}

	res := NewAgonResourceProvider(db, nil)
	list, err := res.Read(ctx, "agon://reports")
	if err != nil || !strings.Contains(list, `"title":"Re-plan"`) || !strings.Contains(list, `"title":"State of play"`) {
		t.Fatalf("expected both reports, got %q %v", list, err)
	}
	schedule, err := res.Read(ctx, "agon://schedule/planned?from="+today)
	if err != nil || !strings.Contains(schedule, `"title":"Far race"`) || !strings.Contains(schedule, `"reportId":"report-`) {
		t.Fatalf("expected the far race in the schedule, got %q %v", schedule, err)
	}
	if _, err := res.Read(ctx, "agon://reports/missing"); err == nil {
		t.Fatalf("expected error for unknown report")
	}
}
